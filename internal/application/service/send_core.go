package service

import (
	"context"
	"time"

	"github.com/brienze1/xenon/internal/application/usecase"
	"github.com/brienze1/xenon/internal/domain/entity"
	"github.com/brienze1/xenon/internal/domain/enums/scriptphase"
	"github.com/brienze1/xenon/pkg/idutils"
	"github.com/brienze1/xenon/pkg/logger"
	"github.com/brienze1/xenon/pkg/timeutils"
)

type sendCall struct {
	observe         sendObserver
	collect         func(entity.ConsoleEntry)
	localId         string
	tabId           string
	aliasId         string
	appVersion      string
	acknowledgement entity.SendAcknowledgement
	request         entity.Request
}

type sentRequest struct {
	sentAt      time.Time
	execution   *entity.SendExecution
	environment *entity.Environment
	secrets     []string
	alias       entity.RequestAlias
	settings    entity.AppSettings
}

func (p *sendPipeline) send(ctx context.Context, call sendCall, runContext entity.RunContext) (*sentRequest, error) {
	localId, tabId, aliasId, request := call.localId, call.tabId, call.aliasId, call.request
	workspace, err := p.findWorkspaceRegistry.FindWorkspace(ctx, localId)
	if err != nil {
		return nil, err
	}
	scopes, err := p.variables.loadIn(ctx, localId, workspace.Path, request.ID, runContext.EnvironmentID)
	if err != nil {
		return nil, err
	}
	scopes = scopes.inRun(runContext)
	alias, err := p.alias(ctx, workspace.Path, request.ID, aliasId)
	if err != nil {
		return nil, err
	}
	if !alias.IsAvailableIn(scopes.environment) {
		return nil, p.unavailableAlias(ctx, workspace.Path, alias)
	}
	effective := usecase.ResolveEffectiveRequest(request, scopes.ancestors, workspace.Path).ForAlias(request.ID, aliasId).WithAuthOwner(tabId)
	preflight := usecase.CheckSendPreflight(request.Inheriting(effective), scopes.context, scopes.environment)
	if preflight.AwaitsConfirmation(call.acknowledgement) {
		return nil, usecase.RejectUnconfirmedSend(preflight)
	}
	if preflight.AwaitsSecretsAcknowledgement(call.acknowledgement) {
		return nil, usecase.RejectUnavailableSecrets(preflight)
	}
	token, err := p.oauthToken(ctx, localId, effective, scopes.context, call.acknowledgement)
	if err != nil {
		return nil, err
	}
	owners, err := p.scriptOwners(ctx, workspace.Path, request, aliasId, scopes.ancestors)
	if err != nil {
		return nil, err
	}
	observe := call.observer()
	if call.observe != nil {
		pre, post := usecase.CollectScriptChain(owners, scriptphase.PreRequest), usecase.CollectScriptChain(owners, scriptphase.PostResponse)
		observe.planned(entity.NewRunRowSteps(p.scanned(ctx, pre), p.scanned(ctx, post)))
	}
	settings, err := p.findAppSettings.FindAppSettings(ctx)
	if err != nil {
		return nil, err
	}
	jarId := runContext.JarID(localId)
	if err := p.loadWorkspaceJar(ctx, localId, runContext); err != nil {
		return nil, err
	}
	cookiesBefore := p.cookies.revision(ctx, jarId)
	secrets := append(scopes.context.SecretValues(), token.SecretsOrNone()...)
	ctx = logger.WithRedactions(ctx, secrets...)
	sentAt := timeutils.Now()
	execution := entity.NewSendExecution(idutils.NewUlid())
	execution.Start(request, scopes.scripts, scopes.vault)
	run := sendRun{pipeline: p, observe: observe, scopes: scopes, token: token, runContext: runContext, collect: call.collect, localId: localId, jarId: jarId, tabId: tabId, aliasId: aliasId, root: workspace.Path, appVersion: call.appVersion, sendId: execution.ID, secrets: secrets, settings: *settings}
	if err := run.execute(ctx, tabId, request, scopes.ancestors, owners, &execution); err != nil {
		return nil, err
	}
	if runContext.UsesWorkspaceJar(localId) {
		if err := p.cookies.settle(ctx, localId, cookiesBefore); err != nil {
			return nil, err
		}
	}
	known := append(secrets, execution.DerivedSecrets(secrets)...)
	p.registerKnownSecrets.Register(ctx, known...)
	return &sentRequest{sentAt: sentAt, execution: &execution, alias: alias, environment: scopes.environment, settings: *settings, secrets: append(known, run.secretsOf(&execution)...)}, nil
}

func (c sendCall) observer() sendObserver {
	if c.observe == nil {
		return unobservedSend{}
	}
	return c.observe
}

func (p *sendPipeline) loadWorkspaceJar(ctx context.Context, localId string, runContext entity.RunContext) error {
	if !runContext.UsesWorkspaceJar(localId) {
		return nil
	}
	return p.cookies.load(ctx, localId)
}
