

<a name="issue_150-v1"></a>
# issue_150.v1

## Table of Contents
- [issue_150.v1.Issue150Service](#issue_150-v1-issue150service)
  - [Workflows](#issue_150-v1-issue150service-workflows)
    - [issue_150.v1.Issue150Service.ExplicitPriority](#issue_150-v1-issue150service-explicitpriority-workflow)
  - [Activities](#issue_150-v1-issue150service-activities)
    - [issue_150.v1.Issue150Service.ExplicitPriority](#issue_150-v1-issue150service-explicitpriority-activity)
    - [issue_150.v1.Issue150Service.UnsetPriority](#issue_150-v1-issue150service-unsetpriority-activity)
- Messages
  - [issue_150.v1.Input](#issue_150-v1-input)
  - [issue_150.v1.Output](#issue_150-v1-output)

<a name="issue_150-v1-services"></a>
## Services

<a name="issue_150-v1-issue150service"></a>
## issue_150.v1.Issue150Service

**Options:**

<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>task_queue</td><td>issue-150-v1</td></tr>
</table>

<a name="issue_150-v1-issue150service-workflows"></a>
### Workflows

---
<a name="issue_150-v1-issue150service-explicitpriority-workflow"></a>
### issue_150.v1.Issue150Service.ExplicitPriority

**Input:** [issue_150.v1.Input](#issue_150-v1-input)



**Output:** [issue_150.v1.Output](#issue_150-v1-output)



**Defaults:**

<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>id_reuse_policy</td><td><pre><code>WORKFLOW_ID_REUSE_POLICY_UNSPECIFIED</code></pre></td></tr>
<tr><td>priority.priority_key</td><td>2</td></tr>
<tr><td>priority.fairness_key</td><td>default</td></tr>
<tr><td>priority.fairness_weight</td><td>1</td></tr>
</table>

<a name="issue_150-v1-issue150service-activities"></a>
### Activities

---
<a name="issue_150-v1-issue150service-explicitpriority-activity"></a>
### issue_150.v1.Issue150Service.ExplicitPriority



**Input:** [issue_150.v1.Input](#issue_150-v1-input)



**Output:** [issue_150.v1.Output](#issue_150-v1-output)



**Defaults:**

<table>
<tr><th>Name</th><th>Value</th></tr>
<tr><td>priority.priority_key</td><td>4</td></tr>
</table>

---
<a name="issue_150-v1-issue150service-unsetpriority-activity"></a>
### issue_150.v1.Issue150Service.UnsetPriority



**Input:** [issue_150.v1.Input](#issue_150-v1-input)



**Output:** [issue_150.v1.Output](#issue_150-v1-output)



<a name="issue_150-v1-messages"></a>
## Messages

<a name="issue_150-v1-input"></a>
### issue_150.v1.Input



<a name="issue_150-v1-output"></a>
### issue_150.v1.Output

