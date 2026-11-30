package docs

import (
	"testing"
	"time"

	temporalv1 "github.com/cludden/protoc-gen-go-temporal/gen/temporal/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func TestParseActivityTimeouts(t *testing.T) {
	const (
		heartbeatTimeout       = 30 * time.Second
		scheduleToCloseTimeout = 2 * time.Minute
	)

	for _, tt := range []struct {
		name            string
		heartbeat       time.Duration
		scheduleToClose time.Duration
	}{
		{name: "heartbeat only", heartbeat: heartbeatTimeout},
		{name: "schedule to close only", scheduleToClose: scheduleToCloseTimeout},
		{name: "both", heartbeat: heartbeatTimeout, scheduleToClose: scheduleToCloseTimeout},
	} {
		t.Run(tt.name, func(t *testing.T) {
			activityOptions := &temporalv1.ActivityOptions{}
			if tt.heartbeat != 0 {
				activityOptions.HeartbeatTimeout = durationpb.New(tt.heartbeat)
			}
			if tt.scheduleToClose != 0 {
				activityOptions.ScheduleToCloseTimeout = durationpb.New(tt.scheduleToClose)
			}
			methodOptions := &descriptorpb.MethodOptions{}
			proto.SetExtension(methodOptions, temporalv1.E_Activity, activityOptions)

			file := &descriptorpb.FileDescriptorProto{
				Name:    proto.String("activity.proto"),
				Package: proto.String("test.v1"),
				Syntax:  proto.String("proto3"),
				Options: &descriptorpb.FileOptions{GoPackage: proto.String("example.com/test/v1")},
				MessageType: []*descriptorpb.DescriptorProto{
					{Name: proto.String("RunRequest")},
					{Name: proto.String("RunResponse")},
				},
				Service: []*descriptorpb.ServiceDescriptorProto{
					{
						Name: proto.String("Test"),
						Method: []*descriptorpb.MethodDescriptorProto{
							{
								Name:       proto.String("Run"),
								InputType:  proto.String(".test.v1.RunRequest"),
								OutputType: proto.String(".test.v1.RunResponse"),
								Options:    methodOptions,
							},
						},
					},
				},
			}
			plugin, err := (protogen.Options{}).New(&pluginpb.CodeGeneratorRequest{
				FileToGenerate: []string{file.GetName()},
				ProtoFile:      []*descriptorpb.FileDescriptorProto{file},
			})
			require.NoError(t, err)

			data, err := Parse(plugin)
			require.NoError(t, err)
			activity := data.Activities["test.v1.Test.Run"]
			require.Equal(t, tt.heartbeat, activity.HeartbeatTimeout)
			require.Equal(t, tt.scheduleToClose, activity.ScheduleToCloseTimeout)
			require.True(t, activity.HasNonDefaultOptions)
		})
	}
}

func TestNormalizeOrdering(t *testing.T) {
	data := &Data{
		Activities: map[string]Activity{
			"a.v1.Svc.Zeta":  {Descriptor: Descriptor{FullName: "a.v1.Svc.Zeta"}, Name: "zeta"},
			"a.v1.Svc.Alpha": {Descriptor: Descriptor{FullName: "a.v1.Svc.Alpha"}, Name: "alpha"},
			"a.v1.Svc.Mid":   {Descriptor: Descriptor{FullName: "a.v1.Svc.Mid"}, Name: "mid"},
		},
		Workflows: map[string]Workflow{
			"a.v1.Svc.Run":    {Descriptor: Descriptor{FullName: "a.v1.Svc.Run"}, Name: "zRun"},
			"a.v1.Svc.Create": {Descriptor: Descriptor{FullName: "a.v1.Svc.Create"}, Name: "aCreate"},
		},
		Queries: map[string]Query{
			"a.v1.Svc.GetThing": {Descriptor: Descriptor{FullName: "a.v1.Svc.GetThing"}, Name: "getThing"},
			"a.v1.Svc.GetOther": {Descriptor: Descriptor{FullName: "a.v1.Svc.GetOther"}, Name: "abcOther"},
		},
		Signals: map[string]Signal{
			"a.v1.Svc.Notify": {Descriptor: Descriptor{FullName: "a.v1.Svc.Notify"}, Name: "yNotify"},
			"a.v1.Svc.Ack":    {Descriptor: Descriptor{FullName: "a.v1.Svc.Ack"}, Name: "aAck"},
		},
		Updates: map[string]Update{
			"a.v1.Svc.UpdateB": {Descriptor: Descriptor{FullName: "a.v1.Svc.UpdateB"}, Name: "bUpdate"},
			"a.v1.Svc.UpdateA": {Descriptor: Descriptor{FullName: "a.v1.Svc.UpdateA"}, Name: "aUpdate"},
		},
		Services: map[string]Service{
			"a.v1.Svc": {
				Descriptor: Descriptor{FullName: "a.v1.Svc"},
				Workflows:  []string{"a.v1.Svc.Run", "a.v1.Svc.Create"},
				Queries:    []string{"a.v1.Svc.GetThing", "a.v1.Svc.GetOther"},
				Signals:    []string{"a.v1.Svc.Notify", "a.v1.Svc.Ack"},
				Updates:    []string{"a.v1.Svc.UpdateB", "a.v1.Svc.UpdateA"},
				Activities: []string{"a.v1.Svc.Zeta", "a.v1.Svc.Alpha", "a.v1.Svc.Mid"},
			},
		},
		Packages: map[string]Package{
			"a.v1": {
				Descriptor: Descriptor{Name: "a.v1"},
				Services:   []string{"a.v1.Zulu", "a.v1.Alpha", "a.v1.Mike"},
				Messages:   []string{"a.v1.Z", "a.v1.A", "a.v1.M"},
				Enums:      []string{"a.v1.Z", "a.v1.A"},
			},
		},
	}

	normalizeOrdering(data)

	svc := data.Services["a.v1.Svc"]
	require.Equal(t, []string{"a.v1.Svc.Create", "a.v1.Svc.Run"}, svc.Workflows, "workflows by display Name")
	require.Equal(t, []string{"a.v1.Svc.GetOther", "a.v1.Svc.GetThing"}, svc.Queries, "queries by display Name")
	require.Equal(t, []string{"a.v1.Svc.Ack", "a.v1.Svc.Notify"}, svc.Signals, "signals by display Name")
	require.Equal(t, []string{"a.v1.Svc.UpdateA", "a.v1.Svc.UpdateB"}, svc.Updates, "updates by display Name")
	require.Equal(t, []string{"a.v1.Svc.Alpha", "a.v1.Svc.Mid", "a.v1.Svc.Zeta"}, svc.Activities, "activities by display Name")

	pkg := data.Packages["a.v1"]
	require.Equal(t, []string{"a.v1.Alpha", "a.v1.Mike", "a.v1.Zulu"}, pkg.Services, "services by FullName")
	require.Equal(t, []string{"a.v1.A", "a.v1.M", "a.v1.Z"}, pkg.Messages, "messages by FullName")
	require.Equal(t, []string{"a.v1.A", "a.v1.Z"}, pkg.Enums, "enums by FullName")
}
