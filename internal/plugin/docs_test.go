package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"
	"time"

	temporalv1 "github.com/cludden/protoc-gen-go-temporal/gen/temporal/v1"
	"github.com/cludden/protoc-gen-go-temporal/internal/plugin/docs"
	"github.com/stretchr/testify/require"
	commonpb "go.temporal.io/api/common/v1"
	enumspb "go.temporal.io/api/enums/v1"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func newDocsTestData() *docs.Data {
	return &docs.Data{
		Activities: map[string]docs.Activity{
			"a.v1.Svc.Act": {Descriptor: docs.Descriptor{FullName: "a.v1.Svc.Act", Package: "a.v1"}},
		},
		Enums: map[string]docs.Enum{},
		Messages: map[string]docs.Message{
			"a.v1.Foo": {Descriptor: docs.Descriptor{FullName: "a.v1.Foo", Package: "a.v1"}},
			"b.v1.Bar": {Descriptor: docs.Descriptor{FullName: "b.v1.Bar", Package: "b.v1"}},
			"c.v1.Baz": {Descriptor: docs.Descriptor{FullName: "c.v1.Baz", Package: "c.v1"}},
		},
		Packages: map[string]docs.Package{
			"a.v1": {Dir: "proto/a/v1", Descriptor: docs.Descriptor{Name: "a.v1"}},
			"b.v1": {Dir: "proto/b/v1", Descriptor: docs.Descriptor{Name: "b.v1"}},
			"c.v1": {Dir: "", Descriptor: docs.Descriptor{Name: "c.v1"}},
		},
		Queries:  map[string]docs.Query{},
		Services: map[string]docs.Service{},
		Signals:  map[string]docs.Signal{},
		Updates:  map[string]docs.Update{},
		Workflows: map[string]docs.Workflow{
			"a.v1.Svc.Run": {Descriptor: docs.Descriptor{FullName: "a.v1.Svc.Run", Package: "a.v1"}},
		},
	}
}

func TestIsDocsDirMode(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "out.md")
	require.NoError(t, os.WriteFile(tmpFile, []byte("x"), 0o644))

	cases := []struct {
		name string
		path string
		want bool
	}{
		{"empty", "", false},
		{"trailing slash", "./docs/", true},
		{"file with extension", "./README.md", false},
		{"existing directory", tmpDir, true},
		{"existing file", tmpFile, false},
		{"extensionless non-existent", filepath.Join(tmpDir, "does-not-exist"), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, isDocsDirMode(tc.path))
		})
	}
}

func TestResolveDocsPackage(t *testing.T) {
	data := newDocsTestData()

	cases := []struct {
		name string
		fqdn string
		want string
	}{
		{"message", "a.v1.Foo", "a.v1"},
		{"workflow", "a.v1.Svc.Run", "a.v1"},
		{"activity", "a.v1.Svc.Act", "a.v1"},
		{"bare package fqdn", "a.v1", "a.v1"},
		{"unknown", "nonexistent.X", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, resolveDocsPackage(tc.fqdn, data))
		})
	}
}

func TestDocslinkFor(t *testing.T) {
	data := newDocsTestData()

	cases := []struct {
		name           string
		fqdn           string
		suffix         string
		currentPkg     string
		data           *docs.Data
		perPkgFilename string
		want           string
	}{
		{"single-file mode (no currentPkg)", "a.v1.Foo", "", "", data, "README.md", "#a-v1-foo"},
		{"nil data", "a.v1.Foo", "", "a.v1", nil, "README.md", "#a-v1-foo"},
		{"intra-package message", "a.v1.Foo", "", "a.v1", data, "README.md", "#a-v1-foo"},
		{"cross-package peer dirs (default filename)", "b.v1.Bar", "", "a.v1", data, "README.md", "../../b/v1/README.md#b-v1-bar"},
		{"cross-package peer dirs (mdx filename)", "b.v1.Bar", "", "a.v1", data, "README.mdx", "../../b/v1/README.mdx#b-v1-bar"},
		{"target with empty Dir falls back to anchor", "c.v1.Baz", "", "a.v1", data, "README.md", "#c-v1-baz"},
		{"workflow with suffix", "a.v1.Svc.Run", "-workflow", "b.v1", data, "README.md", "../../a/v1/README.md#a-v1-svc-run-workflow"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, docslinkFor(tc.fqdn, tc.suffix, tc.currentPkg, tc.data, tc.perPkgFilename))
		})
	}
}

func TestResolvePkgOutPath(t *testing.T) {
	cases := []struct {
		name     string
		outDir   string
		pkgDir   string
		filename string
		want     string
		wantErr  bool
	}{
		{"simple relative + default filename", "out", "a/v1", "README.md", filepath.Join("out", "a", "v1", "README.md"), false},
		{"simple relative + mdx filename", "out", "a/v1", "README.mdx", filepath.Join("out", "a", "v1", "README.mdx"), false},
		{"dot dir", "out", ".", "README.md", filepath.Join("out", "README.md"), false},
		{"trailing slash is normalized", "out", "a/v1/", "README.md", filepath.Join("out", "a", "v1", "README.md"), false},
		{"traversal rejected", "out", "../escape", "README.md", "", true},
		{"absolute rejected", "out", "/etc", "README.md", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolvePkgOutPath(tc.outDir, tc.pkgDir, tc.filename)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestValidateDocsFilename(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"plain README.md", "README.md", false},
		{"docusaurus mdx", "index.mdx", false},
		{"hugo underscore", "_index.md", false},
		{"empty", "", true},
		{"contains forward slash", "docs/README.md", true},
		{"contains backslash", "docs\\README.md", true},
		{"just dot-dot", "..", true},
		{"traversal", "../README.md", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateDocsFilename(tc.input, "docs-filename")
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestRequireDirTemplates(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr bool
		errFrag string
	}{
		{
			name:    "both defined",
			body:    `{{- define "package" -}}p{{- end -}}{{- define "index" -}}i{{- end -}}`,
			wantErr: false,
		},
		{
			name:    "missing package",
			body:    `{{- define "index" -}}i{{- end -}}`,
			wantErr: true,
			errFrag: "package",
		},
		{
			name:    "missing index",
			body:    `{{- define "package" -}}p{{- end -}}`,
			wantErr: true,
			errFrag: "index",
		},
		{
			name:    "missing both",
			body:    `{{- define "message" -}}m{{- end -}}`,
			wantErr: true,
			errFrag: "package",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tpl, err := template.New("docs").Parse(tc.body)
			require.NoError(t, err)
			err = requireDirTemplates(tpl)
			if tc.wantErr {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.errFrag)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestRenderDocsMethodOptions(t *testing.T) {
	method := func(pkg, name string, extension protoreflect.ExtensionType, options proto.Message) *descriptorpb.MethodDescriptorProto {
		opts := &descriptorpb.MethodOptions{}
		proto.SetExtension(opts, extension, options)
		return &descriptorpb.MethodDescriptorProto{
			Name: proto.String(name), InputType: proto.String("." + pkg + ".Request"),
			OutputType: proto.String("." + pkg + ".Request"), Options: opts,
		}
	}
	file := func(pkg, filename string, methods ...*descriptorpb.MethodDescriptorProto) *descriptorpb.FileDescriptorProto {
		return &descriptorpb.FileDescriptorProto{
			Name: proto.String(filename), Package: proto.String(pkg), Syntax: proto.String("proto3"),
			Options:     &descriptorpb.FileOptions{GoPackage: proto.String("example.com/" + pkg)},
			MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Request")}},
			Service:     []*descriptorpb.ServiceDescriptorProto{{Name: proto.String("Service"), Method: methods}},
		}
	}

	workflow := method("a.v1", "Run", temporalv1.E_Workflow, &temporalv1.WorkflowOptions{
		Aliases: []string{"legacy-run"}, EnableEagerStart: true, WaitForCancellation: true,
		Nexus:                    &temporalv1.NexusOperationOptions{Name: "run-op", Disabled: true},
		Priority:                 &commonpb.Priority{PriorityKey: 3},
		TypedSearchAttributes:    "string.test = \"a&b\"\nint64.count = 1",
		VersioningBehavior:       enumspb.VERSIONING_BEHAVIOR_PINNED,
		WorkflowIdConflictPolicy: enumspb.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING,
		Patches:                  []*temporalv1.Patch{{Version: temporalv1.Patch_PV_64}},
		Query: []*temporalv1.WorkflowOptions_Query{
			{Ref: "b.v1.Service.State", Xns: &temporalv1.XNSActivityOptions{TaskQueue: "query-override"}},
			{Ref: "LocalState", Xns: &temporalv1.XNSActivityOptions{}},
		},
		Signal: []*temporalv1.WorkflowOptions_Signal{{
			Ref: "Notify", Start: true,
			Cli: &temporalv1.CLICommandOptions{Aliases: []string{"notify-and-start"}},
			Xns: &temporalv1.XNSActivityOptions{ScheduleToStartTimeout: durationpb.New(0)},
		}},
		Update: []*temporalv1.WorkflowOptions_Update{{
			Ref: "Change", Start: true, Validate: proto.Bool(false),
			WorkflowIdConflictPolicy: enumspb.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
			Cli:                      &temporalv1.CLICommandOptions{Ignore: true},
			Xns:                      &temporalv1.XNSActivityOptions{Name: "update-override"},
		}},
	})
	proto.SetExtension(workflow.Options, temporalv1.E_Command, &temporalv1.CommandOptions{Ignore: true}) //nolint:staticcheck
	activitiesAndWorkflow := file("a.v1", "a/v1/options.proto", workflow,
		method("a.v1", "Priority", temporalv1.E_Activity, &temporalv1.ActivityOptions{
			Priority: &commonpb.Priority{PriorityKey: 4, FairnessKey: "tenant <2>", FairnessWeight: 1.25},
		}),
		method("a.v1", "Timeouts", temporalv1.E_Activity, &temporalv1.ActivityOptions{
			HeartbeatTimeout:       durationpb.New(30 * time.Second),
			ScheduleToCloseTimeout: durationpb.New(2 * time.Minute),
			ScheduleToStartTimeout: durationpb.New(5 * time.Second),
			StartToCloseTimeout:    durationpb.New(0),
		}),
		method("a.v1", "ZeroHeartbeat", temporalv1.E_Activity, &temporalv1.ActivityOptions{
			HeartbeatTimeout: durationpb.New(0),
		}),
		method("a.v1", "ZeroScheduleToStart", temporalv1.E_Activity, &temporalv1.ActivityOptions{
			ScheduleToStartTimeout: durationpb.New(0),
		}),
		method("a.v1", "UnsetActivity", temporalv1.E_Activity, &temporalv1.ActivityOptions{Priority: &commonpb.Priority{}}),
		method("a.v1", "LocalState", temporalv1.E_Query, &temporalv1.QueryOptions{}),
		method("a.v1", "Notify", temporalv1.E_Signal, &temporalv1.SignalOptions{
			Xns: &temporalv1.XNSActivityOptions{Name: "signal-xns"},
		}),
		method("a.v1", "Change", temporalv1.E_Update, &temporalv1.UpdateOptions{
			Id:           "id-<change>",
			Xns:          &temporalv1.XNSActivityOptions{Name: "update-xns"},
			WaitForStage: temporalv1.WaitPolicy_WAIT_POLICY_COMPLETED,
			WaitPolicy:   temporalv1.WaitPolicy_WAIT_POLICY_ADMITTED,
		}),
		method("a.v1", "LegacyWait", temporalv1.E_Update, &temporalv1.UpdateOptions{
			WaitPolicy: temporalv1.WaitPolicy_WAIT_POLICY_ACCEPTED,
		}),
		method("a.v1", "CurrentWait", temporalv1.E_Update, &temporalv1.UpdateOptions{
			WaitForStage: temporalv1.WaitPolicy_WAIT_POLICY_ADMITTED,
		}),
		method("a.v1", "XNSOnly", temporalv1.E_Update, &temporalv1.UpdateOptions{
			Xns: &temporalv1.XNSActivityOptions{TaskQueue: "update-only"},
		}),
		method("a.v1", "UnsetUpdate", temporalv1.E_Update, &temporalv1.UpdateOptions{}),
	)
	queries := file("b.v1", "b/v1/options.proto",
		method("b.v1", "State", temporalv1.E_Query, &temporalv1.QueryOptions{
			Name: "custom-state",
			Xns: &temporalv1.XNSActivityOptions{
				ParentClosePolicy: temporalv1.ParentClosePolicy_PARENT_CLOSE_POLICY_REQUEST_CANCEL,
			},
		}),
		method("b.v1", "CLIOnly", temporalv1.E_Query, &temporalv1.QueryOptions{
			Cli: &temporalv1.CLICommandOptions{Name: "inspect", Usage: "a<b", Aliases: []string{"look"}},
		}),
	)
	p, err := (protogen.Options{}).New(&pluginpb.CodeGeneratorRequest{
		ProtoFile:      []*descriptorpb.FileDescriptorProto{activitiesAndWorkflow, queries},
		FileToGenerate: []string{activitiesAndWorkflow.GetName(), queries.GetName()},
	})
	require.NoError(t, err)

	for _, tc := range []struct {
		name      string
		directory bool
		queryLink string
	}{
		{name: "single file", queryLink: "#custom-state-query"},
		{name: "per package", directory: true, queryLink: "../../b/v1/options.md#custom-state-query"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			out := filepath.Join(dir, "all.md")
			aDoc, bDoc := out, out
			if tc.directory {
				out = dir
				aDoc = filepath.Join(dir, "a/v1/options.md")
				bDoc = filepath.Join(dir, "b/v1/options.md")
			}
			require.NoError(t, renderDocs(p, &Config{
				DocsOut: out, DocsTemplate: "basic", DocsFilename: "options.md", DocsIndex: "index.md",
			}))
			a, err := os.ReadFile(aDoc)
			require.NoError(t, err)
			b, err := os.ReadFile(bDoc)
			require.NoError(t, err)

			section := func(doc []byte, anchor string) string {
				_, body, ok := strings.Cut(string(doc), "<a name=\""+anchor+"\"></a>")
				require.True(t, ok, "missing anchor %s", anchor)
				body, _, _ = strings.Cut(body, "\n---\n")
				body, _, _ = strings.Cut(body, "\n## ")
				return body
			}
			for _, entry := range []struct {
				anchor string
				values []string
			}{
				{"a-v1-service-priority-activity", []string{
					"priority.priority_key</td><td>4", "priority.fairness_key</td><td>tenant &lt;2&gt;", "priority.fairness_weight</td><td>1.25",
				}},
				{"a-v1-service-timeouts-activity", []string{
					"heartbeat_timeout</td><td>30 seconds", "schedule_to_close_timeout</td><td>2 minutes",
					"schedule_to_start_timeout</td><td>5 seconds", "start_to_close_timeout</td><td>0 seconds",
				}},
				{"a-v1-service-zeroheartbeat-activity", []string{"**Defaults:**", "<tr><td>heartbeat_timeout</td><td>0 seconds</td></tr>"}},
				{"a-v1-service-zeroscheduletostart-activity", []string{"**Defaults:**", "<tr><td>schedule_to_start_timeout</td><td>0 seconds</td></tr>"}},
				{"a-v1-service-run-workflow", []string{
					"aliases</td><td>legacy-run", "enable_eager_start</td><td>true", "nexus.disabled</td><td>true",
					"nexus.name</td><td>run-op", "priority.priority_key</td><td>3", "versioning_behavior</td><td><code>VERSIONING_BEHAVIOR_PINNED",
					"string.test = &#34;a&amp;b&#34;\nint64.count = 1", "wait_for_cancellation</td><td>true",
					"WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING", "WORKFLOW_ID_CONFLICT_POLICY_FAIL", "PVM_ENABLED",
					"command.ignore (deprecated)</td><td>true", "href=\"" + tc.queryLink + "\"", "xns.task_queue</td><td>query-override",
					"href=\"#a-v1-service-localstate-query\"", "xns</td><td><code>{}</code>",
					"notify-and-start", "xns.schedule_to_start_timeout</td><td>0 seconds", "start</td><td>true",
					"validate</td><td>false", "cli.ignore</td><td>true", "xns.name</td><td>update-override",
				}},
				{"a-v1-service-notify-signal", []string{"xns.name</td><td>signal-xns"}},
				{"a-v1-service-change-update", []string{"id-&lt;change&gt;", "WAIT_POLICY_COMPLETED", "xns.name</td><td>update-xns"}},
				{"a-v1-service-legacywait-update", []string{"wait_for_stage</td><td><code>WAIT_POLICY_ACCEPTED"}},
				{"a-v1-service-currentwait-update", []string{"wait_for_stage</td><td><code>WAIT_POLICY_ADMITTED"}},
				{"a-v1-service-xnsonly-update", []string{"xns.task_queue</td><td>update-only"}},
			} {
				body := section(a, entry.anchor)
				for _, value := range entry.values {
					require.Contains(t, body, value, entry.anchor)
				}
			}
			require.NotContains(t, section(a, "a-v1-service-change-update"), "WAIT_POLICY_ADMITTED")
			require.NotContains(t, section(a, "a-v1-service-zeroheartbeat-activity"), "<td>schedule_to_start_timeout</td>")
			require.NotContains(t, section(a, "a-v1-service-zeroscheduletostart-activity"), "<td>heartbeat_timeout</td>")
			require.NotContains(t, section(a, "a-v1-service-unsetactivity-activity"), "**Defaults:**")
			require.NotContains(t, section(a, "a-v1-service-unsetupdate-update"), "**Defaults:**")
			require.Contains(t, section(b, "custom-state-query"), "xns.parent_close_policy</td><td><code>PARENT_CLOSE_POLICY_REQUEST_CANCEL")
			require.Contains(t, section(b, "b-v1-service-clionly-query"), "cli.usage</td><td><pre><code>a&lt;b")
		})
	}
}

func TestRenderDocsServiceOptions(t *testing.T) {
	configured := &descriptorpb.ServiceOptions{}
	proto.SetExtension(configured, temporalv1.E_Service, &temporalv1.ServiceOptions{
		TaskQueue: "work<&>",
		Namespace: "legacy",
		Nexus:     &temporalv1.NexusServiceOptions{Enabled: true, Name: "gateway"},
		Patches:   []*temporalv1.Patch{{Version: temporalv1.Patch_PV_64}},
	})
	proto.SetExtension(configured, temporalv1.E_Cli, &temporalv1.CLIOptions{
		Ignore: true, Name: "run", Usage: "a < b", Aliases: []string{"r", "execute"},
	})

	queueOnly := &descriptorpb.ServiceOptions{}
	proto.SetExtension(queueOnly, temporalv1.E_Service, &temporalv1.ServiceOptions{TaskQueue: "queue-only"})
	cliOnly := &descriptorpb.ServiceOptions{}
	proto.SetExtension(cliOnly, temporalv1.E_Cli, &temporalv1.CLIOptions{Aliases: []string{"co"}})
	empty := &descriptorpb.ServiceOptions{}
	proto.SetExtension(empty, temporalv1.E_Service, &temporalv1.ServiceOptions{Nexus: &temporalv1.NexusServiceOptions{}})
	proto.SetExtension(empty, temporalv1.E_Cli, &temporalv1.CLIOptions{})
	workflow := &descriptorpb.MethodOptions{}
	proto.SetExtension(workflow, temporalv1.E_Workflow, &temporalv1.WorkflowOptions{EnableEagerStart: true})
	file := &descriptorpb.FileDescriptorProto{
		Name: proto.String("a/v1/service.proto"), Package: proto.String("a.v1"), Syntax: proto.String("proto3"),
		Options:        &descriptorpb.FileOptions{GoPackage: proto.String("example.com/a/v1")},
		MessageType:    []*descriptorpb.DescriptorProto{{Name: proto.String("Request")}},
		SourceCodeInfo: &descriptorpb.SourceCodeInfo{},
	}
	cases := []struct {
		name    string
		options *descriptorpb.ServiceOptions
		rows    []string
	}{
		{"configured", configured, []string{
			"task_queue</td><td>work&lt;&amp;&gt;", "namespace (deprecated)</td><td>legacy",
			"patches</td><td><code>PV_64</code>, <code>PVM_ENABLED</code>",
			"nexus.enabled</td><td>true", "nexus.name</td><td>gateway",
			"cli.ignore</td><td>true", "cli.name</td><td>run",
			"cli.usage</td><td><pre><code>a &lt; b</code></pre>", "cli.aliases</td><td>r, execute",
		}},
		{"queue", queueOnly, []string{"task_queue</td><td>queue-only"}},
		{"cli", cliOnly, []string{"cli.aliases</td><td>co"}},
		{"empty", empty, nil},
		{"unset", nil, nil},
	}
	for _, tc := range cases {
		serviceIndex := int32(len(file.Service))
		file.SourceCodeInfo.Location = append(file.SourceCodeInfo.Location, &descriptorpb.SourceCodeInfo_Location{
			Path: []int32{6, serviceIndex}, Span: []int32{serviceIndex, 0, 1}, LeadingComments: proto.String(tc.name + " description"),
		})
		file.Service = append(file.Service, &descriptorpb.ServiceDescriptorProto{
			Name: proto.String(tc.name), Options: tc.options,
			Method: []*descriptorpb.MethodDescriptorProto{{
				Name: proto.String("Run"), InputType: proto.String(".a.v1.Request"),
				OutputType: proto.String(".a.v1.Request"), Options: workflow,
			}},
		})
	}
	p, err := (protogen.Options{}).New(&pluginpb.CodeGeneratorRequest{
		ProtoFile: []*descriptorpb.FileDescriptorProto{file}, FileToGenerate: []string{file.GetName()},
	})
	require.NoError(t, err)

	for _, mode := range []string{"single file", "per package"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			out := filepath.Join(dir, "all.md")
			docPath := out
			if mode == "per package" {
				out = dir
				docPath = filepath.Join(dir, "a/v1/README.md")
			}
			require.NoError(t, renderDocs(p, &Config{
				DocsOut: out, DocsTemplate: "basic", DocsFilename: "README.md", DocsIndex: "README.md",
			}))
			doc, err := os.ReadFile(docPath)
			require.NoError(t, err)
			for _, tc := range cases {
				_, service, ok := strings.Cut(string(doc), "## a.v1."+tc.name+"\n")
				require.True(t, ok, tc.name)
				section, methods, ok := strings.Cut(service, "### Workflows")
				require.True(t, ok, tc.name)
				require.Contains(t, methods, "enable_eager_start</td><td>true")
				description, options, hasTable := strings.Cut(section, "**Options:**")
				require.Contains(t, description, tc.name+" description")
				require.Equal(t, len(tc.rows) > 0, hasTable, tc.name)
				require.Equal(t, len(tc.rows), strings.Count(options, "<tr><td>"), tc.name)
				for _, row := range tc.rows {
					require.Contains(t, options, row)
				}
			}
		})
	}
}
