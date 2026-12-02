

<a name="test-activity-v1"></a>
# test.activity.v1

## Table of Contents
- [test.activity.v1.Example](#test-activity-v1-example)
  - [Activities](#test-activity-v1-example-activities)
    - [test.activity.v1.Example.Bar](#test-activity-v1-example-bar-activity)
    - [test.activity.v1.Example.Baz](#test-activity-v1-example-baz-activity)
    - [test.activity.v1.Example.Foo](#test-activity-v1-example-foo-activity)
    - [test.activity.v1.Example.Qux](#test-activity-v1-example-qux-activity)
- Messages
  - [test.activity.v1.BarInput](#test-activity-v1-barinput)
  - [test.activity.v1.BazOutput](#test-activity-v1-bazoutput)
  - [test.activity.v1.FooInput](#test-activity-v1-fooinput)
  - [test.activity.v1.FooOutput](#test-activity-v1-foooutput)

<a name="test-activity-v1-services"></a>
## Services

<a name="test-activity-v1-example"></a>
## test.activity.v1.Example

**Options:**

<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>task_queue</td><td>example-v1</td></tr>
</table>

<a name="test-activity-v1-example-activities"></a>
### Activities

---
<a name="test-activity-v1-example-bar-activity"></a>
### test.activity.v1.Example.Bar



**Input:** [test.activity.v1.BarInput](#test-activity-v1-barinput)

<table>
<tr>
<th>Attribute</th>
<th>Type</th>
<th>Description</th>
</tr>
<tr>
<td>input</td>
<td>string</td>
<td><pre>
json_name: input
go_name: Input</pre></td>
</tr>
</table>

**Defaults:**

<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>start_to_close_timeout</td><td>10 seconds</td></tr>
</table>

---
<a name="test-activity-v1-example-baz-activity"></a>
### test.activity.v1.Example.Baz



**Output:** [test.activity.v1.BazOutput](#test-activity-v1-bazoutput)

<table>
<tr>
<th>Attribute</th>
<th>Type</th>
<th>Description</th>
</tr>
<tr>
<td>output</td>
<td>string</td>
<td><pre>
json_name: output
go_name: Output</pre></td>
</tr>
</table>

**Defaults:**

<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>start_to_close_timeout</td><td>10 seconds</td></tr>
</table>

---
<a name="test-activity-v1-example-foo-activity"></a>
### test.activity.v1.Example.Foo



**Input:** [test.activity.v1.FooInput](#test-activity-v1-fooinput)

<table>
<tr>
<th>Attribute</th>
<th>Type</th>
<th>Description</th>
</tr>
<tr>
<td>input</td>
<td>string</td>
<td><pre>
json_name: input
go_name: Input</pre></td>
</tr>
</table>

**Output:** [test.activity.v1.FooOutput](#test-activity-v1-foooutput)

<table>
<tr>
<th>Attribute</th>
<th>Type</th>
<th>Description</th>
</tr>
<tr>
<td>output</td>
<td>string</td>
<td><pre>
json_name: output
go_name: Output</pre></td>
</tr>
</table>

**Defaults:**

<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>start_to_close_timeout</td><td>10 seconds</td></tr>
</table>

---
<a name="test-activity-v1-example-qux-activity"></a>
### test.activity.v1.Example.Qux



**Defaults:**

<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>start_to_close_timeout</td><td>10 seconds</td></tr>
</table>

<a name="test-activity-v1-messages"></a>
## Messages

<a name="test-activity-v1-barinput"></a>
### test.activity.v1.BarInput

<table>
<tr>
<th>Attribute</th>
<th>Type</th>
<th>Description</th>
</tr>
<tr>
<td>input</td>
<td>string</td>
<td><pre>
json_name: input
go_name: Input</pre></td>
</tr>
</table>



<a name="test-activity-v1-bazoutput"></a>
### test.activity.v1.BazOutput

<table>
<tr>
<th>Attribute</th>
<th>Type</th>
<th>Description</th>
</tr>
<tr>
<td>output</td>
<td>string</td>
<td><pre>
json_name: output
go_name: Output</pre></td>
</tr>
</table>



<a name="test-activity-v1-fooinput"></a>
### test.activity.v1.FooInput

<table>
<tr>
<th>Attribute</th>
<th>Type</th>
<th>Description</th>
</tr>
<tr>
<td>input</td>
<td>string</td>
<td><pre>
json_name: input
go_name: Input</pre></td>
</tr>
</table>



<a name="test-activity-v1-foooutput"></a>
### test.activity.v1.FooOutput

<table>
<tr>
<th>Attribute</th>
<th>Type</th>
<th>Description</th>
</tr>
<tr>
<td>output</td>
<td>string</td>
<td><pre>
json_name: output
go_name: Output</pre></td>
</tr>
</table>

