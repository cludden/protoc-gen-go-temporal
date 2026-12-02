package docs

import (
	"bufio"
	"bytes"
	"container/list"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	patch "github.com/alta/protopatch/patch/gopb"
	temporalv1 "github.com/cludden/protoc-gen-go-temporal/gen/temporal/v1"
	commonpb "go.temporal.io/api/common/v1"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

type (
	Activity struct {
		Descriptor
		Comments                  Comments
		Deprecated                bool
		HasHeartbeatTimeout       bool
		HasNonDefaultOptions      bool
		HasScheduleToCloseTimeout bool
		HasScheduleToStartTimeout bool
		HasStartToCloseTimeout    bool
		HeartbeatTimeout          time.Duration
		Input                     string
		Name                      string
		Output                    string
		Priority                  *commonpb.Priority
		RetryPolicy               *RetryPolicy
		ScheduleToCloseTimeout    time.Duration
		ScheduleToStartTimeout    time.Duration
		StartToCloseTimeout       time.Duration
		WaitForCancellation       bool
		TaskQueue                 string
	}

	Comments struct {
		Leading       string
		LeadingLines  []string
		Trailing      string
		TrailingLines []string
	}

	Data struct {
		Activities         map[string]Activity
		Enums              map[string]Enum
		Messages           map[string]Message
		ReferencedMessages map[string][]string
		Packages           map[string]Package
		Queries            map[string]Query
		Services           map[string]Service
		Signals            map[string]Signal
		Updates            map[string]Update
		Workflows          map[string]Workflow
	}

	Descriptor struct {
		Name     string
		FullName string
		Package  string
		File     File
	}

	Enum struct {
		Descriptor
		Comments Comments
		Values   []EnumValue
	}

	EnumValue struct {
		Name     string
		Comments Comments
	}

	Field struct {
		Descriptor
		Comments Comments
		GoName   string
		GoTags   string
		JSONName string
		Type     string
	}

	File struct {
		Name string
		Path string
	}

	Message struct {
		Descriptor
		Comments Comments
		Enums    []string
		Fields   map[string]Field
		Messages []string
	}

	Package struct {
		Descriptor
		Dir                  string
		Enums                []string
		HasTemporalResources bool
		Messages             []string
		ReferencedMessages   []string
		Services             []string
	}

	Query struct {
		Descriptor
		CLI                  *temporalv1.CLICommandOptions
		CommandIgnore        bool
		Patches              []*temporalv1.Patch
		Comments             Comments
		Deprecated           bool
		HasNonDefaultOptions bool
		Input                string
		Name                 string
		Output               string
		XNS                  *XNS
	}

	RetryPolicy struct {
		BackoffCoefficient     float64
		InitialInterval        time.Duration
		MaxAttempts            int
		MaxInterval            time.Duration
		NonRetryableErrorTypes []string
	}

	Service struct {
		Descriptor
		Activities           []string
		CLI                  *temporalv1.CLIOptions
		Comments             Comments
		Deprecated           bool
		HasNonDefaultOptions bool
		HasTemporalResources bool
		Namespace            string
		Nexus                *temporalv1.NexusServiceOptions
		Patches              []*temporalv1.Patch
		Queries              []string
		Signals              []string
		TaskQueue            string
		Updates              []string
		Workflows            []string
	}

	Signal struct {
		Descriptor
		CLI                  *temporalv1.CLICommandOptions
		CommandIgnore        bool
		Patches              []*temporalv1.Patch
		Comments             Comments
		Deprecated           bool
		HasNonDefaultOptions bool
		Input                string
		Name                 string
		XNS                  *XNS
	}

	Update struct {
		Descriptor
		ID                   string
		CLI                  *temporalv1.CLICommandOptions
		CommandIgnore        bool
		Patches              []*temporalv1.Patch
		Comments             Comments
		Deprecated           bool
		HasNonDefaultOptions bool
		Input                string
		Name                 string
		Output               string
		Validate             bool
		WaitPolicy           string
		WaitForStage         string
		XNS                  *XNS
	}

	Workflow struct {
		Descriptor
		Aliases                  []string
		EnableEagerStart         bool
		Nexus                    *temporalv1.NexusOperationOptions
		Priority                 *commonpb.Priority
		TypedSearchAttributes    string
		VersioningBehavior       string
		WorkflowIDConflictPolicy string
		CLI                      *temporalv1.CLICommandOptions
		CommandIgnore            bool
		Patches                  []*temporalv1.Patch
		Comments                 Comments
		Deprecated               bool
		ExecutionTimeout         time.Duration
		ID                       string
		IDReusePolicy            string
		Input                    string
		Name                     string
		Output                   string
		ParentClosePolicy        string
		Queries                  map[string]WorkflowQuery
		RetryPolicy              *RetryPolicy
		RunTimeout               time.Duration
		SearchAttributes         string
		Signals                  map[string]WorkflowSignal
		TaskQueue                string
		TaskTimeout              time.Duration
		Updates                  map[string]WorkflowUpdate
		WaitForCancellation      bool
		XNS                      *XNS
	}

	WorkflowQuery struct {
		XNS *XNS
	}

	WorkflowSignal struct {
		CLI   *temporalv1.CLICommandOptions
		Start bool
		XNS   *XNS
	}

	WorkflowUpdate struct {
		CLI                      *temporalv1.CLICommandOptions
		Start                    bool
		Validate                 *bool
		WorkflowIDConflictPolicy string
		XNS                      *XNS
	}

	XNS struct {
		ExplicitlyEmpty           bool
		ParentClosePolicy         string
		HasHeartbeatInterval      bool
		HasHeartbeatTimeout       bool
		HasScheduleToCloseTimeout bool
		HasScheduleToStartTimeout bool
		HasStartToCloseTimeout    bool
		HeartbeatInterval         time.Duration
		HeartbeatTimeout          time.Duration
		Name                      string
		RetryPolicy               *RetryPolicy
		ScheduleToCloseTimeout    time.Duration
		ScheduleToStartTimeout    time.Duration
		StartToCloseTimeout       time.Duration
		TaskQueue                 string
	}
)

func Parse(p *protogen.Plugin) (*Data, error) {
	data := &Data{
		Activities: map[string]Activity{},
		Enums:      map[string]Enum{},
		Messages:   map[string]Message{},
		Packages:   map[string]Package{},
		Queries:    map[string]Query{},
		Services:   map[string]Service{},
		Signals:    map[string]Signal{},
		Updates:    map[string]Update{},
		Workflows:  map[string]Workflow{},
	}

	refs := newVisitor().walk(p)
	data.ReferencedMessages = refs

	for _, f := range p.Files {
		pkgName := f.Proto.GetPackage()
		file := File{
			Name: string(f.Desc.Name()),
			Path: f.Desc.Path(),
		}

		pkg, ok := data.Packages[pkgName]
		if !ok {
			pkg = Package{
				Descriptor: Descriptor{
					Name: pkgName,
				},
				Dir:                path.Dir(f.Desc.Path()),
				Enums:              []string{},
				Messages:           []string{},
				ReferencedMessages: refs[pkgName],
				Services:           []string{},
			}
		}

		for _, e := range f.Enums {
			enum := parseEnum(file, pkgName, e)
			pkg.Enums = append(pkg.Enums, enum.FullName)
			data.Enums[string(e.Desc.FullName())] = enum
		}

		seen := map[string]struct{}{}
		messages := list.New()
		for _, msg := range f.Messages {
			messages.PushBack(msg)
			seen[string(msg.Desc.FullName())] = struct{}{}
		}

		for rawmsg := messages.Front(); rawmsg != nil; rawmsg = rawmsg.Next() {
			m := rawmsg.Value.(*protogen.Message)
			msgParent := m.Desc.ParentFile()
			msgFile := File{
				Name: string(msgParent.Name()),
				Path: msgParent.Path(),
			}
			msgPkg := string(msgParent.Package())
			msg := Message{
				Comments: parseComments(m.Comments),
				Descriptor: Descriptor{
					Name:     string(m.Desc.Name()),
					FullName: string(m.Desc.FullName()),
					File:     msgFile,
					Package:  msgPkg,
				},
				Enums:    []string{},
				Fields:   map[string]Field{},
				Messages: []string{},
			}

			for _, e := range m.Enums {
				enum := parseEnum(msgFile, msgPkg, e)
				pkg.Enums = append(pkg.Enums, enum.FullName)
				data.Enums[string(e.Desc.FullName())] = enum
			}

			for _, fl := range m.Fields {
				field := Field{
					Comments: parseComments(fl.Comments),
					Descriptor: Descriptor{
						Name:     string(fl.Desc.Name()),
						FullName: string(fl.Desc.FullName()),
						File:     msgFile,
						Package:  msgPkg,
					},
					GoName:   fl.GoName,
					JSONName: fl.Desc.JSONName(),
				}

				if opts, ok := proto.GetExtension(fl.Desc.Options(), patch.E_Field).(*patch.Options); ok {
					if v := opts.GetName(); v != "" {
						field.GoName = v
					}
					if v := opts.GetTags(); v != "" {
						field.GoTags = v
					}
				}

				switch fl.Desc.Kind() {
				case protoreflect.EnumKind:
					field.Type = string(fl.Enum.Desc.FullName())
					msg.Enums = append(msg.Enums, string(fl.Enum.Desc.FullName()))
				case protoreflect.MessageKind:
					field.Type = string(fl.Message.Desc.FullName())
					msg.Messages = append(msg.Messages, string(fl.Message.Desc.FullName()))
					if _, ok := seen[string(fl.Message.Desc.FullName())]; !ok {
						messages.PushBack(fl.Message)
						seen[string(fl.Message.Desc.FullName())] = struct{}{}
					}

				default:
					field.Type = fl.Desc.Kind().String()
				}
				msg.Fields[string(fl.Desc.Name())] = field
			}

			pkg.Messages = append(pkg.Messages, msg.FullName)
			data.Messages[string(m.Desc.FullName())] = msg
		}

		for _, s := range f.Services {
			opts, ok := proto.GetExtension(s.Desc.Options(), temporalv1.E_Service).(*temporalv1.ServiceOptions)
			if !ok {
				continue
			}
			cli, _ := proto.GetExtension(s.Desc.Options(), temporalv1.E_Cli).(*temporalv1.CLIOptions)

			svc := Service{
				Activities: []string{},
				CLI:        cli,
				Comments:   parseComments(s.Comments),
				Descriptor: Descriptor{
					Name:     string(s.Desc.Name()),
					FullName: string(s.Desc.FullName()),
					File:     file,
					Package:  pkgName,
				},
				Namespace: opts.GetNamespace(), //nolint:staticcheck
				Nexus:     opts.GetNexus(),
				Patches:   opts.GetPatches(),
				Queries:   []string{},
				Signals:   []string{},
				TaskQueue: opts.GetTaskQueue(),
				Updates:   []string{},
				Workflows: []string{},
			}
			svc.HasNonDefaultOptions = svc.TaskQueue != "" || svc.Namespace != "" || len(svc.Patches) > 0 ||
				svc.Nexus.GetEnabled() || svc.Nexus.GetName() != "" || hasCLIOptions(cli)

			for _, m := range s.Methods {
				methodOptions := m.Desc.Options().(*descriptorpb.MethodOptions)
				command, _ := proto.GetExtension(methodOptions, temporalv1.E_Command).(*temporalv1.CommandOptions) //nolint:staticcheck
				if opts, ok := proto.GetExtension(methodOptions, temporalv1.E_Workflow).(*temporalv1.WorkflowOptions); ok && opts != nil {
					workflow := Workflow{
						CLI:                      parseCLI(opts.GetCli()),
						CommandIgnore:            command.GetIgnore(),
						Patches:                  opts.GetPatches(),
						Comments:                 parseComments(m.Comments),
						Deprecated:               methodOptions.GetDeprecated(),
						ExecutionTimeout:         opts.GetExecutionTimeout().AsDuration(),
						Aliases:                  opts.GetAliases(),
						EnableEagerStart:         opts.GetEnableEagerStart(),
						Nexus:                    opts.GetNexus(),
						Priority:                 parsePriority(opts.GetPriority()),
						TypedSearchAttributes:    strings.TrimSpace(opts.GetTypedSearchAttributes()),
						VersioningBehavior:       enumOption(opts.GetVersioningBehavior()),
						WorkflowIDConflictPolicy: enumOption(opts.GetWorkflowIdConflictPolicy()),
						Descriptor: Descriptor{
							Name:     string(m.Desc.Name()),
							FullName: string(m.Desc.FullName()),
							File:     file,
							Package:  pkgName,
						},
						ID:                  opts.GetId(),
						IDReusePolicy:       opts.GetIdReusePolicy().String(),
						Queries:             map[string]WorkflowQuery{},
						RetryPolicy:         parseRetryPolicy(opts.GetRetryPolicy()),
						RunTimeout:          opts.GetRunTimeout().AsDuration(),
						SearchAttributes:    strings.TrimSpace(opts.GetSearchAttributes()),
						Signals:             map[string]WorkflowSignal{},
						TaskQueue:           strings.TrimSpace(opts.GetTaskQueue()),
						TaskTimeout:         opts.GetTaskTimeout().AsDuration(),
						Updates:             map[string]WorkflowUpdate{},
						WaitForCancellation: opts.GetWaitForCancellation(),
						XNS:                 parseXNS(opts.GetXns()),
					}

					if notEmpty(m.Input) {
						workflow.Input = string(m.Input.Desc.FullName())

					}
					if notEmpty(m.Output) {
						workflow.Output = string(m.Output.Desc.FullName())
					}

					if v := opts.GetName(); v != "" {
						workflow.Name = v
					} else {
						workflow.Name = string(m.Desc.FullName())
					}
					if v := opts.GetParentClosePolicy(); v != temporalv1.ParentClosePolicy_PARENT_CLOSE_POLICY_UNSPECIFIED {
						workflow.ParentClosePolicy = v.String()
					}

					for _, q := range opts.GetQuery() {
						workflow.Queries[methodRef(m.Desc.FullName(), q.GetRef())] = WorkflowQuery{
							XNS: parseXNSOverride(q.GetXns()),
						}
					}
					for _, s := range opts.GetSignal() {
						workflow.Signals[methodRef(m.Desc.FullName(), s.GetRef())] = WorkflowSignal{
							CLI:   parseCLI(s.GetCli()),
							Start: s.GetStart(),
							XNS:   parseXNSOverride(s.GetXns()),
						}
					}
					for _, u := range opts.GetUpdate() {
						workflow.Updates[methodRef(m.Desc.FullName(), u.GetRef())] = WorkflowUpdate{
							CLI:                      parseCLI(u.GetCli()),
							Start:                    u.GetStart(),
							Validate:                 u.Validate,
							WorkflowIDConflictPolicy: enumOption(u.GetWorkflowIdConflictPolicy()),
							XNS:                      parseXNSOverride(u.GetXns()),
						}
					}

					svc.Workflows = append(svc.Workflows, workflow.FullName)
					data.Workflows[workflow.FullName] = workflow
				}

				if opts, ok := proto.GetExtension(methodOptions, temporalv1.E_Query).(*temporalv1.QueryOptions); ok && opts != nil {
					query := Query{
						CLI:           parseCLI(opts.GetCli()),
						CommandIgnore: command.GetIgnore(),
						Patches:       opts.GetPatches(),
						Comments:      parseComments(m.Comments),
						Deprecated:    methodOptions.GetDeprecated(),
						Descriptor: Descriptor{
							Name:     string(m.Desc.Name()),
							FullName: string(m.Desc.FullName()),
							File:     file,
							Package:  pkgName,
						},
						XNS: parseXNS(opts.GetXns()),
					}

					if notEmpty(m.Input) {
						query.Input = string(m.Input.Desc.FullName())

					}
					if notEmpty(m.Output) {
						query.Output = string(m.Output.Desc.FullName())
					}

					if v := opts.GetName(); v != "" {
						query.Name = v
					} else {
						query.Name = string(m.Desc.FullName())
					}

					query.HasNonDefaultOptions = query.XNS != nil || query.CLI != nil || query.CommandIgnore || len(query.Patches) > 0

					svc.Queries = append(svc.Queries, query.FullName)
					data.Queries[query.FullName] = query
				}

				if opts, ok := proto.GetExtension(methodOptions, temporalv1.E_Signal).(*temporalv1.SignalOptions); ok && opts != nil {
					signal := Signal{
						CLI:           parseCLI(opts.GetCli()),
						CommandIgnore: command.GetIgnore(),
						Patches:       opts.GetPatches(),
						Comments:      parseComments(m.Comments),
						Deprecated:    methodOptions.GetDeprecated(),
						Descriptor: Descriptor{
							Name:     string(m.Desc.Name()),
							FullName: string(m.Desc.FullName()),
							File:     file,
							Package:  pkgName,
						},
						XNS: parseXNS(opts.GetXns()),
					}

					if notEmpty(m.Input) {
						signal.Input = string(m.Input.Desc.FullName())
					}

					if v := opts.GetName(); v != "" {
						signal.Name = v
					} else {
						signal.Name = string(m.Desc.FullName())
					}

					signal.HasNonDefaultOptions = signal.XNS != nil || signal.CLI != nil || signal.CommandIgnore || len(signal.Patches) > 0

					svc.Signals = append(svc.Signals, signal.FullName)
					data.Signals[signal.FullName] = signal
				}

				if opts, ok := proto.GetExtension(methodOptions, temporalv1.E_Update).(*temporalv1.UpdateOptions); ok && opts != nil {
					update := Update{
						CLI:           parseCLI(opts.GetCli()),
						CommandIgnore: command.GetIgnore(),
						Patches:       opts.GetPatches(),
						Comments:      parseComments(m.Comments),
						Deprecated:    methodOptions.GetDeprecated(),
						Descriptor: Descriptor{
							Name:     string(m.Desc.Name()),
							FullName: string(m.Desc.FullName()),
							File:     file,
							Package:  pkgName,
						},
						ID:       opts.GetId(),
						Validate: opts.GetValidate(),
						XNS:      parseXNS(opts.GetXns()),
					}

					if notEmpty(m.Input) {
						update.Input = string(m.Input.Desc.FullName())
					}
					if notEmpty(m.Output) {
						update.Output = string(m.Output.Desc.FullName())
					}

					if v := opts.GetName(); v != "" {
						update.Name = v
					} else {
						update.Name = string(m.Desc.FullName())
					}
					update.WaitPolicy = enumOption(opts.GetWaitPolicy()) //nolint:staticcheck
					update.WaitForStage = enumOption(opts.GetWaitForStage())
					if update.WaitForStage == "" {
						update.WaitForStage = update.WaitPolicy
					}

					update.HasNonDefaultOptions = update.ID != "" || update.Validate ||
						update.WaitForStage != "" || update.XNS != nil || update.CLI != nil ||
						update.CommandIgnore || len(update.Patches) > 0

					svc.Updates = append(svc.Updates, update.FullName)
					data.Updates[update.FullName] = update
				}

				if opts, ok := proto.GetExtension(methodOptions, temporalv1.E_Activity).(*temporalv1.ActivityOptions); ok && opts != nil {
					activity := Activity{
						Comments:   parseComments(m.Comments),
						Deprecated: methodOptions.GetDeprecated(),
						Descriptor: Descriptor{
							Name:     string(m.Desc.Name()),
							FullName: string(m.Desc.FullName()),
							File:     file,
							Package:  pkgName,
						},
						HasHeartbeatTimeout:       opts.GetHeartbeatTimeout() != nil,
						HasScheduleToCloseTimeout: opts.GetScheduleToCloseTimeout() != nil,
						HasScheduleToStartTimeout: opts.GetScheduleToStartTimeout() != nil,
						HasStartToCloseTimeout:    opts.GetStartToCloseTimeout() != nil,
						HeartbeatTimeout:          opts.GetHeartbeatTimeout().AsDuration(),
						Priority:                  parsePriority(opts.GetPriority()),
						RetryPolicy:               parseRetryPolicy(opts.GetRetryPolicy()),
						ScheduleToCloseTimeout:    opts.GetScheduleToCloseTimeout().AsDuration(),
						ScheduleToStartTimeout:    opts.GetScheduleToStartTimeout().AsDuration(),
						StartToCloseTimeout:       opts.GetStartToCloseTimeout().AsDuration(),
						WaitForCancellation:       opts.GetWaitForCancellation(),
						TaskQueue:                 opts.GetTaskQueue(),
					}

					if notEmpty(m.Input) {
						activity.Input = string(m.Input.Desc.FullName())
					}
					if notEmpty(m.Output) {
						activity.Output = string(m.Output.Desc.FullName())
					}

					if v := opts.GetName(); v != "" {
						activity.Name = v
					} else {
						activity.Name = string(m.Desc.FullName())
					}

					switch {
					case activity.HasHeartbeatTimeout,
						activity.RetryPolicy != nil,
						activity.HasScheduleToCloseTimeout,
						activity.HasScheduleToStartTimeout,
						activity.HasStartToCloseTimeout,
						activity.Priority != nil,
						activity.WaitForCancellation,
						activity.TaskQueue != "":
						activity.HasNonDefaultOptions = true
					}

					svc.Activities = append(svc.Activities, activity.FullName)
					data.Activities[activity.FullName] = activity
				}
			}

			if len(svc.Activities) > 0 || len(svc.Queries) > 0 || len(svc.Signals) > 0 || len(svc.Updates) > 0 || len(svc.Workflows) > 0 {
				pkg.HasTemporalResources, svc.HasTemporalResources = true, true
			}

			pkg.Services = append(pkg.Services, svc.FullName)
			data.Services[string(s.Desc.FullName())] = svc
		}

		data.Packages[pkgName] = pkg
	}

	normalizeOrdering(data)

	return data, nil
}

// normalizeOrdering sorts every list rendered by docs templates so output is
// stable and lexicographic. Service-scoped slices (workflows, queries,
// signals, updates, activities) are sorted by the item's display Name (which
// may differ from FullName when overridden by proto options); package-scoped
// slices use FullName since services/messages/enums have no separate display
// Name.
func normalizeOrdering(data *Data) {
	for fn, svc := range data.Services {
		sortByDisplayName(svc.Workflows, func(s string) string { return data.Workflows[s].Name })
		sortByDisplayName(svc.Queries, func(s string) string { return data.Queries[s].Name })
		sortByDisplayName(svc.Signals, func(s string) string { return data.Signals[s].Name })
		sortByDisplayName(svc.Updates, func(s string) string { return data.Updates[s].Name })
		sortByDisplayName(svc.Activities, func(s string) string { return data.Activities[s].Name })
		data.Services[fn] = svc
	}
	for name, pkg := range data.Packages {
		sort.Strings(pkg.Services)
		sort.Strings(pkg.Messages)
		sort.Strings(pkg.Enums)
		data.Packages[name] = pkg
	}
}

func sortByDisplayName(s []string, displayOf func(string) string) {
	sort.SliceStable(s, func(i, j int) bool {
		return displayOf(s[i]) < displayOf(s[j])
	})
}

func notEmpty(msg *protogen.Message) bool {
	return msg.Desc.FullName() != "google.protobuf.Empty"
}

func parseComment(cmt string) (string, []string) {
	var b bytes.Buffer
	var lines []string
	for s := bufio.NewScanner(strings.NewReader(cmt)); s.Scan(); {
		line := strings.TrimPrefix(s.Text(), "// ")
		if line == "//" {
			line = ""
		}
		fmt.Fprintln(&b, line)
		lines = append(lines, line)
	}
	return b.String(), lines
}

func parseComments(c protogen.CommentSet) Comments {
	leading, leadingLines := parseComment(c.Leading.String())
	trailing, trailingLines := parseComment(c.Trailing.String())
	return Comments{
		Leading:       leading,
		LeadingLines:  leadingLines,
		Trailing:      trailing,
		TrailingLines: trailingLines,
	}
}

func parseEnum(file File, pkgName string, e *protogen.Enum) Enum {
	enum := Enum{
		Comments: parseComments(e.Comments),
		Descriptor: Descriptor{
			Name:     string(e.Desc.Name()),
			FullName: string(e.Desc.FullName()),
			File:     file,
			Package:  pkgName,
		},
		Values: []EnumValue{},
	}
	for _, v := range e.Values {
		enum.Values = append(enum.Values, EnumValue{
			Name:     string(v.Desc.Name()),
			Comments: parseComments(v.Comments),
		})
	}
	return enum
}

func methodRef(parent protoreflect.FullName, ref string) string {
	if strings.Contains(ref, ".") {
		return ref
	}
	return string(parent.Parent().Append(protoreflect.Name(ref)))
}

// enumOption returns the protobuf spelling of a configured enum value.
func enumOption(value protoreflect.Enum) string {
	if value.Number() == 0 {
		return ""
	}
	if descriptor := value.Descriptor().Values().ByNumber(value.Number()); descriptor != nil {
		return string(descriptor.Name())
	}
	return fmt.Sprint(value.Number())
}

func hasCLIOptions(opts interface {
	GetIgnore() bool
	GetName() string
	GetUsage() string
	GetAliases() []string
}) bool {
	return opts.GetIgnore() || opts.GetName() != "" || opts.GetUsage() != "" || len(opts.GetAliases()) > 0
}

func parseCLI(opts *temporalv1.CLICommandOptions) *temporalv1.CLICommandOptions {
	if hasCLIOptions(opts) {
		return opts
	}
	return nil
}

func parsePriority(opts *commonpb.Priority) *commonpb.Priority {
	if opts.GetPriorityKey() != 0 || opts.GetFairnessKey() != "" || opts.GetFairnessWeight() != 0 {
		return opts
	}
	return nil
}

func parseRetryPolicy(rp *temporalv1.RetryPolicy) *RetryPolicy {
	if rp == nil {
		return nil
	}
	result := &RetryPolicy{
		BackoffCoefficient:     rp.GetBackoffCoefficient(),
		InitialInterval:        rp.GetInitialInterval().AsDuration(),
		MaxAttempts:            int(rp.GetMaxAttempts()),
		MaxInterval:            rp.GetMaxInterval().AsDuration(),
		NonRetryableErrorTypes: rp.GetNonRetryableErrorTypes(),
	}
	if result.BackoffCoefficient != 0 || result.InitialInterval > 0 || result.MaxAttempts != 0 || result.MaxInterval > 0 || len(result.NonRetryableErrorTypes) > 0 {
		return result
	}
	return nil
}

func parseXNS(opts *temporalv1.XNSActivityOptions) *XNS {
	if opts == nil {
		return nil
	}
	result := &XNS{
		ParentClosePolicy:         enumOption(opts.GetParentClosePolicy()),
		HasHeartbeatInterval:      opts.GetHeartbeatInterval().IsValid(),
		HasHeartbeatTimeout:       opts.GetHeartbeatTimeout().IsValid(),
		HasScheduleToCloseTimeout: opts.GetScheduleToCloseTimeout().IsValid(),
		HasScheduleToStartTimeout: opts.GetScheduleToStartTimeout().IsValid(),
		HasStartToCloseTimeout:    opts.GetStartToCloseTimeout().IsValid(),
		HeartbeatInterval:         opts.GetHeartbeatInterval().AsDuration(),
		HeartbeatTimeout:          opts.GetHeartbeatTimeout().AsDuration(),
		Name:                      opts.GetName(),
		RetryPolicy:               parseRetryPolicy(opts.GetRetryPolicy()),
		ScheduleToCloseTimeout:    opts.GetScheduleToCloseTimeout().AsDuration(),
		ScheduleToStartTimeout:    opts.GetScheduleToStartTimeout().AsDuration(),
		StartToCloseTimeout:       opts.GetStartToCloseTimeout().AsDuration(),
		TaskQueue:                 opts.GetTaskQueue(),
	}
	if result.HasHeartbeatInterval || result.HasHeartbeatTimeout || result.Name != "" ||
		result.ParentClosePolicy != "" || result.RetryPolicy != nil || result.HasScheduleToCloseTimeout ||
		result.HasScheduleToStartTimeout || result.HasStartToCloseTimeout || result.TaskQueue != "" {
		return result
	}
	return nil
}

func parseXNSOverride(opts *temporalv1.XNSActivityOptions) *XNS {
	xns := parseXNS(opts)
	if opts != nil && xns == nil {
		// A present override replaces the method's settings even when empty.
		return &XNS{ExplicitlyEmpty: true}
	}
	return xns
}
