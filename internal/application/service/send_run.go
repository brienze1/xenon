package service

import (
	"context"
	"slices"
	"time"

	"github.com/brienze1/xenon/internal/application/usecase"
	"github.com/brienze1/xenon/internal/domain/entity"
	"github.com/brienze1/xenon/internal/domain/enums/scriptphase"
	"github.com/brienze1/xenon/pkg/idutils"
	"github.com/brienze1/xenon/pkg/logger"
	"github.com/brienze1/xenon/pkg/timeutils"
)

type sendRun struct {
	pipeline   *sendPipeline
	observe    sendObserver
	scopes     *requestScopes
	caller     *entity.ScriptRef
	token      *entity.OAuth2Token
	localId    string
	jarId      string
	tabId      string
	aliasId    string
	root       string
	appVersion string
	sendId     string
	secrets    []string
	collect    func(entity.ConsoleEntry)
	runContext entity.RunContext
	settings   entity.AppSettings
	depth      int
	step       int
}

func (r sendRun) plan(ctx context.Context, owners []entity.ScriptOwner, execution *entity.SendExecution) {
	r.observe.planned(func() []entity.RunRowStep {
		pre := r.scanned(ctx, execution, usecase.CollectScriptChain(owners, scriptphase.PreRequest))
		post := r.scanned(ctx, execution, usecase.CollectScriptChain(owners, scriptphase.PostResponse))
		return entity.NewRunRowSteps(pre, post)
	})
}

func (r sendRun) scanned(ctx context.Context, execution *entity.SendExecution, chain []entity.ScriptRef) []entity.ScriptScanned {
	scanned := make([]entity.ScriptScanned, 0, len(chain))
	for _, script := range chain {
		scanned = append(scanned, entity.ScriptScanned{Script: script, Scan: r.scan(ctx, execution, script)})
	}
	return scanned
}

func (r sendRun) scan(ctx context.Context, execution *entity.SendExecution, script entity.ScriptRef) entity.ScriptScan {
	scope := execution.ScriptContext(entity.ScriptContext{IterationData: r.runContext.IterationData})
	return r.pipeline.scanScript.Scan(ctx, script, scope).WithSecretsMasked(r.mask(r.secretsOf(execution)))
}

func (r sendRun) execute(ctx context.Context, tabId string, request entity.Request, ancestors []entity.Collection, owners []entity.ScriptOwner, execution *entity.SendExecution) error {
	location := request.Location(ancestors)
	pre := usecase.CollectScriptChain(owners, scriptphase.PreRequest)
	r.runScripts(ctx, execution, request, location, pre, 0)
	requestStep := len(pre)
	if !execution.ShouldSend() {
		r.observe.skipRest(requestStep)
		return nil
	}
	r.observe.stepStarted(requestStep)
	if err := r.send(ctx, tabId, request, ancestors, execution); err != nil {
		return err
	}
	r.observe.stepFinished(requestStep, !execution.RunsPostScripts(), nil)
	if !execution.RunsPostScripts() {
		r.observe.skipRest(requestStep + 1)
		return nil
	}
	r.runScripts(ctx, execution, request, location, usecase.CollectScriptChain(owners, scriptphase.PostResponse), requestStep+1)
	return nil
}

func (r sendRun) runScripts(ctx context.Context, execution *entity.SendExecution, request entity.Request, location []string, chain []entity.ScriptRef, firstStep int) {
	for offset, script := range chain {
		step := firstStep + offset
		before, vaultBefore := execution.Scopes, cloneVault(execution.Vault)
		cookies := execution.ScriptCookies()
		info := r.runContext.ScriptInfo(entity.NewScriptInfo(request.ID, request.Name, script.OwnerName, location))
		base := entity.NewScriptContext(info, r.runContext.IterationData, cookies, cookies, r.dynamic(ctx), r.console(ctx, execution, script))
		base.Tests = r.tests(execution, step)
		r.observe.stepListed(step, func() entity.ScriptScan { return r.scan(ctx, execution, script) })
		r.observe.stepStarted(step)
		run := r.pipeline.runScript.Run(ctx, script, execution.ScriptContext(base), r.calledBy(script, step), r, r.settings)
		mask := r.mask(r.secretsOf(execution))
		execution.AddRun(run)
		ids, ats := consoleStamps(run.ConsoleEntryCount())
		r.log(ctx, run.ConsoleEntries(ids, r.sendId, ats, mask)...)
		if err := r.keepVariables(ctx, before, run, vaultBefore); err != nil {
			logger.Warn(ctx, err, "The variable changes of a script could not be saved", map[string]any{"script": script.Label()})
			r.log(ctx, entity.NewConsoleErrorEntry(idutils.NewUlid(), r.sendId, entity.NewUnsavedVariablesError(script, err.Error()), timeutils.Now()).WithSecretsMasked(mask))
		}
		r.observe.stepFinished(step, run.HasFailed(), r.maskedTests(run.Tests, r.mask(r.secretsOf(execution))))
		if run.StopsSend() {
			r.observe.skipRest(step + 1)
			return
		}
	}
}

func (r sendRun) keepVariables(ctx context.Context, before entity.ScriptScopes, run entity.ScriptRun, vaultBefore map[string]string) error {
	if !r.runContext.KeepsVariables() {
		r.runContext.Variables.Apply(before, run.Scopes, vaultBefore, run.Vault)
		return nil
	}
	return r.pipeline.scriptVariables.persist(ctx, r.localId, r.root, entity.ScriptScopeRefs(r.scopes.environment, r.scopes.ancestors), before, run.Scopes, vaultBefore, run.Vault)
}

func (r sendRun) send(ctx context.Context, tabId string, request entity.Request, ancestors []entity.Collection, execution *entity.SendExecution) error {
	resolved, resolvedAncestors := usecase.ResolveRequestVariables(execution.Request, ancestors, r.variables(execution), r.dynamic(ctx))
	effective := usecase.ResolveEffectiveRequest(resolved, resolvedAncestors, r.root).WithCookieJar(r.jarId)
	effective = effective.WithAutoHeaders(usecase.ComputeAutoHeaders(effective, r.appVersion, r.pipeline.cookies.header(ctx, r.jarId, effective))).ForAlias(resolved.ID, r.aliasId).WithAuthOwner(r.tabId)
	effective, err := r.authorize(ctx, effective)
	if err != nil {
		return err
	}
	effective, response, err := r.exchange(ctx, effective)
	if err != nil {
		return err
	}
	response = response.WithMaskedValues(r.secrets).WithSentRequest(request)
	if r.runContext.KeepsResponseFor(tabId, r.depth > 0) {
		if err := r.pipeline.saveResponse.Save(ctx, r.runContext.ResponseKeyFor(tabId, r.depth > 0), response); err != nil {
			return err
		}
	}
	execution.RecordResponse(effective, response)
	r.log(ctx, r.requestEntry(effective, response, r.depth > 0).WithSecretsMasked(r.mask(r.secretsOf(execution))))
	return nil
}

func (r sendRun) authorize(ctx context.Context, request entity.EffectiveRequest) (entity.EffectiveRequest, error) {
	auth := request.Auth
	switch {
	case auth.IsApiKey():
		return usecase.ApplyApiKey(request, auth.ApiKey), nil
	case auth.IsOAuth2():
		return usecase.ApplyOAuthToken(request, auth.OAuth2, r.token), nil
	case auth.IsAwsV4():
		signed, err := r.pipeline.signAwsRequest.Sign(ctx, request, auth.AwsV4)
		if err != nil {
			return request, err
		}
		return *signed, nil
	default:
		return request, nil
	}
}

func (r sendRun) exchange(ctx context.Context, request entity.EffectiveRequest) (entity.EffectiveRequest, entity.Response, error) {
	if !request.Auth.IsDigest() {
		return request, r.pipeline.sendHttpRequest.Send(ctx, request), nil
	}
	digest := request.Auth.Digest
	stored, err := r.pipeline.findDigestState.FindDigestState(ctx, r.localId, request.AuthOwner)
	if err != nil {
		return request, entity.Response{}, err
	}
	if state := digest.KnownState(stored); state != nil {
		if request, err = r.answerDigest(ctx, request, *state); err != nil {
			return request, entity.Response{}, err
		}
	}
	response := r.pipeline.sendHttpRequest.Send(ctx, request)
	challenge, challenged := response.DigestChallenge()
	if !challenged || !digest.RetriesChallenge() {
		return request, response, nil
	}
	r.log(ctx, r.requestEntry(request, response.WithMaskedValues(r.secrets), false).WithSecretsMasked(r.mask(r.secrets)))
	fresh, readable := r.pipeline.answerDigest.ReadChallenge(ctx, challenge)
	if !readable {
		return request, response, nil
	}
	if request, err = r.answerDigest(ctx, request, *fresh); err != nil {
		return request, entity.Response{}, err
	}
	return request, r.pipeline.sendHttpRequest.Send(ctx, request), nil
}

func (r sendRun) answerDigest(ctx context.Context, request entity.EffectiveRequest, state entity.DigestState) (entity.EffectiveRequest, error) {
	next := state.Next()
	header, err := r.pipeline.answerDigest.Answer(ctx, request, request.Auth.Digest, next)
	if err != nil {
		return request, err
	}
	if err := r.pipeline.saveDigestState.SaveDigestState(ctx, r.localId, request.AuthOwner, next); err != nil {
		return request, err
	}
	return request.WithHeader(entity.HeaderAuthorization, header), nil
}

func (r sendRun) variables(execution *entity.SendExecution) entity.VariableContext {
	return execution.Variables(r.scopes.context).WithVault(execution.Vault)
}

func (r sendRun) dynamic(ctx context.Context) entity.DynamicValue {
	return func(name string) (string, bool) {
		return r.pipeline.generateDynamicValue.Generate(ctx, name)
	}
}

func (r sendRun) console(ctx context.Context, execution *entity.SendExecution, script entity.ScriptRef) entity.ScriptLogSink {
	return func(log entity.ScriptLog) {
		if log.IsClear() {
			r.clear(ctx)
			return
		}
		secrets := r.secretsOf(execution)
		if log.HasScopes() {
			secrets = append(secrets, r.scopes.context.WithScriptScopes(*log.Scopes).SecretValues()...)
		}
		entry := entity.NewConsoleLogEntry(idutils.NewUlid(), r.sendId, script, log, timeutils.Now())
		r.log(ctx, entry.WithSecretsMasked(r.mask(secrets)))
	}
}

func (r sendRun) log(ctx context.Context, entries ...entity.ConsoleEntry) {
	if r.runContext.Collects() {
		for _, entry := range entries {
			r.collect(entry)
		}
	}
	if r.runContext.WritesConsole() {
		r.pipeline.console.append(ctx, entries...)
	}
}

func (r sendRun) clear(ctx context.Context) {
	if r.runContext.WritesConsole() {
		r.pipeline.console.clear(ctx)
	}
}

func (r sendRun) requestEntry(request entity.EffectiveRequest, response entity.Response, nested bool) entity.ConsoleEntry {
	script := r.caller
	if !nested {
		script = nil
	}
	return entity.NewConsoleRequestEntry(idutils.NewUlid(), r.sendId, script, nested, request, response, timeutils.Now())
}

func (r sendRun) calledBy(script entity.ScriptRef, step int) sendRun {
	r.caller = &script
	r.step = step
	return r
}

func (r sendRun) tests(execution *entity.SendExecution, step int) entity.ScriptTestSink {
	return func(test entity.TestResult) {
		r.observe.testRecorded(step, r.maskedTests([]entity.TestResult{test}, r.mask(r.secretsOf(execution)))[0])
	}
}

func (r sendRun) maskedTests(tests []entity.TestResult, mask func(string) (string, bool)) []entity.TestResult {
	return entity.RunRowResult{Tests: tests}.WithSecretsMasked(mask).Tests
}

func (r sendRun) secretsOf(execution *entity.SendExecution) []string {
	return append(slices.Clone(r.secrets), r.variables(execution).SecretValues()...)
}

func (r sendRun) mask(secrets []string) func(string) (string, bool) {
	return func(text string) (string, bool) {
		return usecase.MaskSecrets(text, secrets)
	}
}

func consoleStamps(count int) ([]string, []time.Time) {
	ids := make([]string, 0, count)
	ats := make([]time.Time, 0, count)
	for range count {
		ids = append(ids, idutils.NewUlid())
		ats = append(ats, timeutils.Now())
	}
	return ids, ats
}
