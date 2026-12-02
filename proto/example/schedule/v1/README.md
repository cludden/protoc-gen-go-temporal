

<a name="example-schedule-v1"></a>
# example.schedule.v1

## Table of Contents
- [example.schedule.v1.Example](#example-schedule-v1-example)
  - [Workflows](#example-schedule-v1-example-workflows)
    - [example.schedule.v1.Schedule](#example-schedule-v1-schedule-workflow)
- Messages
  - [example.schedule.v1.ScheduleInput](#example-schedule-v1-scheduleinput)
  - [example.schedule.v1.ScheduleOutput](#example-schedule-v1-scheduleoutput)

<a name="example-schedule-v1-services"></a>
## Services

<a name="example-schedule-v1-example"></a>
## example.schedule.v1.Example

**Options:**

<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>task_queue</td><td>schedule-v1</td></tr>
</table>

<a name="example-schedule-v1-example-workflows"></a>
### Workflows

---
<a name="example-schedule-v1-schedule-workflow"></a>
### example.schedule.v1.Schedule

**Input:** [example.schedule.v1.ScheduleInput](#example-schedule-v1-scheduleinput)



**Output:** [example.schedule.v1.ScheduleOutput](#example-schedule-v1-scheduleoutput)

<table>
<tr>
<th>Attribute</th>
<th>Type</th>
<th>Description</th>
</tr>
<tr>
<td>started_at</td>
<td><a href="../../../google/protobuf/README.md#google-protobuf-timestamp">google.protobuf.Timestamp</a></td>
<td><pre>
json_name: startedAt
go_name: StartedAt</pre></td>
</tr>
</table>

**Defaults:**

<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>id_reuse_policy</td><td><pre><code>WORKFLOW_ID_REUSE_POLICY_UNSPECIFIED</code></pre></td></tr>
</table>

<a name="example-schedule-v1-messages"></a>
## Messages

<a name="example-schedule-v1-scheduleinput"></a>
### example.schedule.v1.ScheduleInput



<a name="example-schedule-v1-scheduleoutput"></a>
### example.schedule.v1.ScheduleOutput

<table>
<tr>
<th>Attribute</th>
<th>Type</th>
<th>Description</th>
</tr>
<tr>
<td>started_at</td>
<td><a href="../../../google/protobuf/README.md#google-protobuf-timestamp">google.protobuf.Timestamp</a></td>
<td><pre>
json_name: startedAt
go_name: StartedAt</pre></td>
</tr>
</table>

