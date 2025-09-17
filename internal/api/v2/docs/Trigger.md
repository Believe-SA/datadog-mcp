# Trigger

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiTrigger** | [**APITrigger**](APITrigger.md) |  | 
**StartStepNames** | Pointer to **[]string** | A list of steps that run first after a trigger fires. | [optional] 
**AppTrigger** | **map[string]interface{}** | Trigger a workflow from an App. | 
**CaseTrigger** | [**CaseTrigger**](CaseTrigger.md) |  | 
**ChangeEventTrigger** | **map[string]interface{}** | Trigger a workflow from a Change Event. | 
**DatabaseMonitoringTrigger** | **map[string]interface{}** | Trigger a workflow from Database Monitoring. | 
**DashboardTrigger** | **map[string]interface{}** | Trigger a workflow from a Dashboard. | 
**GithubWebhookTrigger** | [**GithubWebhookTrigger**](GithubWebhookTrigger.md) |  | 
**IncidentTrigger** | [**IncidentTrigger**](IncidentTrigger.md) |  | 
**MonitorTrigger** | [**MonitorTrigger**](MonitorTrigger.md) |  | 
**NotebookTrigger** | **map[string]interface{}** | Trigger a workflow from a Notebook. | 
**ScheduleTrigger** | [**ScheduleTrigger**](ScheduleTrigger.md) |  | 
**SecurityTrigger** | [**SecurityTrigger**](SecurityTrigger.md) |  | 
**SelfServiceTrigger** | **map[string]interface{}** | Trigger a workflow from Self Service. | 
**SlackTrigger** | **map[string]interface{}** | Trigger a workflow from Slack. The workflow must be published. | 
**SoftwareCatalogTrigger** | **map[string]interface{}** | Trigger a workflow from Software Catalog. | 
**WorkflowTrigger** | **map[string]interface{}** | Trigger a workflow from the Datadog UI. Only required if no other trigger exists. | 

## Methods

### NewTrigger

`func NewTrigger(apiTrigger APITrigger, appTrigger map[string]interface{}, caseTrigger CaseTrigger, changeEventTrigger map[string]interface{}, databaseMonitoringTrigger map[string]interface{}, dashboardTrigger map[string]interface{}, githubWebhookTrigger GithubWebhookTrigger, incidentTrigger IncidentTrigger, monitorTrigger MonitorTrigger, notebookTrigger map[string]interface{}, scheduleTrigger ScheduleTrigger, securityTrigger SecurityTrigger, selfServiceTrigger map[string]interface{}, slackTrigger map[string]interface{}, softwareCatalogTrigger map[string]interface{}, workflowTrigger map[string]interface{}, ) *Trigger`

NewTrigger instantiates a new Trigger object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTriggerWithDefaults

`func NewTriggerWithDefaults() *Trigger`

NewTriggerWithDefaults instantiates a new Trigger object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiTrigger

`func (o *Trigger) GetApiTrigger() APITrigger`

GetApiTrigger returns the ApiTrigger field if non-nil, zero value otherwise.

### GetApiTriggerOk

`func (o *Trigger) GetApiTriggerOk() (*APITrigger, bool)`

GetApiTriggerOk returns a tuple with the ApiTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiTrigger

`func (o *Trigger) SetApiTrigger(v APITrigger)`

SetApiTrigger sets ApiTrigger field to given value.


### GetStartStepNames

`func (o *Trigger) GetStartStepNames() []string`

GetStartStepNames returns the StartStepNames field if non-nil, zero value otherwise.

### GetStartStepNamesOk

`func (o *Trigger) GetStartStepNamesOk() (*[]string, bool)`

GetStartStepNamesOk returns a tuple with the StartStepNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartStepNames

`func (o *Trigger) SetStartStepNames(v []string)`

SetStartStepNames sets StartStepNames field to given value.

### HasStartStepNames

`func (o *Trigger) HasStartStepNames() bool`

HasStartStepNames returns a boolean if a field has been set.

### GetAppTrigger

`func (o *Trigger) GetAppTrigger() map[string]interface{}`

GetAppTrigger returns the AppTrigger field if non-nil, zero value otherwise.

### GetAppTriggerOk

`func (o *Trigger) GetAppTriggerOk() (*map[string]interface{}, bool)`

GetAppTriggerOk returns a tuple with the AppTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppTrigger

`func (o *Trigger) SetAppTrigger(v map[string]interface{})`

SetAppTrigger sets AppTrigger field to given value.


### GetCaseTrigger

`func (o *Trigger) GetCaseTrigger() CaseTrigger`

GetCaseTrigger returns the CaseTrigger field if non-nil, zero value otherwise.

### GetCaseTriggerOk

`func (o *Trigger) GetCaseTriggerOk() (*CaseTrigger, bool)`

GetCaseTriggerOk returns a tuple with the CaseTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaseTrigger

`func (o *Trigger) SetCaseTrigger(v CaseTrigger)`

SetCaseTrigger sets CaseTrigger field to given value.


### GetChangeEventTrigger

`func (o *Trigger) GetChangeEventTrigger() map[string]interface{}`

GetChangeEventTrigger returns the ChangeEventTrigger field if non-nil, zero value otherwise.

### GetChangeEventTriggerOk

`func (o *Trigger) GetChangeEventTriggerOk() (*map[string]interface{}, bool)`

GetChangeEventTriggerOk returns a tuple with the ChangeEventTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangeEventTrigger

`func (o *Trigger) SetChangeEventTrigger(v map[string]interface{})`

SetChangeEventTrigger sets ChangeEventTrigger field to given value.


### GetDatabaseMonitoringTrigger

`func (o *Trigger) GetDatabaseMonitoringTrigger() map[string]interface{}`

GetDatabaseMonitoringTrigger returns the DatabaseMonitoringTrigger field if non-nil, zero value otherwise.

### GetDatabaseMonitoringTriggerOk

`func (o *Trigger) GetDatabaseMonitoringTriggerOk() (*map[string]interface{}, bool)`

GetDatabaseMonitoringTriggerOk returns a tuple with the DatabaseMonitoringTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabaseMonitoringTrigger

`func (o *Trigger) SetDatabaseMonitoringTrigger(v map[string]interface{})`

SetDatabaseMonitoringTrigger sets DatabaseMonitoringTrigger field to given value.


### GetDashboardTrigger

`func (o *Trigger) GetDashboardTrigger() map[string]interface{}`

GetDashboardTrigger returns the DashboardTrigger field if non-nil, zero value otherwise.

### GetDashboardTriggerOk

`func (o *Trigger) GetDashboardTriggerOk() (*map[string]interface{}, bool)`

GetDashboardTriggerOk returns a tuple with the DashboardTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardTrigger

`func (o *Trigger) SetDashboardTrigger(v map[string]interface{})`

SetDashboardTrigger sets DashboardTrigger field to given value.


### GetGithubWebhookTrigger

`func (o *Trigger) GetGithubWebhookTrigger() GithubWebhookTrigger`

GetGithubWebhookTrigger returns the GithubWebhookTrigger field if non-nil, zero value otherwise.

### GetGithubWebhookTriggerOk

`func (o *Trigger) GetGithubWebhookTriggerOk() (*GithubWebhookTrigger, bool)`

GetGithubWebhookTriggerOk returns a tuple with the GithubWebhookTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGithubWebhookTrigger

`func (o *Trigger) SetGithubWebhookTrigger(v GithubWebhookTrigger)`

SetGithubWebhookTrigger sets GithubWebhookTrigger field to given value.


### GetIncidentTrigger

`func (o *Trigger) GetIncidentTrigger() IncidentTrigger`

GetIncidentTrigger returns the IncidentTrigger field if non-nil, zero value otherwise.

### GetIncidentTriggerOk

`func (o *Trigger) GetIncidentTriggerOk() (*IncidentTrigger, bool)`

GetIncidentTriggerOk returns a tuple with the IncidentTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncidentTrigger

`func (o *Trigger) SetIncidentTrigger(v IncidentTrigger)`

SetIncidentTrigger sets IncidentTrigger field to given value.


### GetMonitorTrigger

`func (o *Trigger) GetMonitorTrigger() MonitorTrigger`

GetMonitorTrigger returns the MonitorTrigger field if non-nil, zero value otherwise.

### GetMonitorTriggerOk

`func (o *Trigger) GetMonitorTriggerOk() (*MonitorTrigger, bool)`

GetMonitorTriggerOk returns a tuple with the MonitorTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorTrigger

`func (o *Trigger) SetMonitorTrigger(v MonitorTrigger)`

SetMonitorTrigger sets MonitorTrigger field to given value.


### GetNotebookTrigger

`func (o *Trigger) GetNotebookTrigger() map[string]interface{}`

GetNotebookTrigger returns the NotebookTrigger field if non-nil, zero value otherwise.

### GetNotebookTriggerOk

`func (o *Trigger) GetNotebookTriggerOk() (*map[string]interface{}, bool)`

GetNotebookTriggerOk returns a tuple with the NotebookTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotebookTrigger

`func (o *Trigger) SetNotebookTrigger(v map[string]interface{})`

SetNotebookTrigger sets NotebookTrigger field to given value.


### GetScheduleTrigger

`func (o *Trigger) GetScheduleTrigger() ScheduleTrigger`

GetScheduleTrigger returns the ScheduleTrigger field if non-nil, zero value otherwise.

### GetScheduleTriggerOk

`func (o *Trigger) GetScheduleTriggerOk() (*ScheduleTrigger, bool)`

GetScheduleTriggerOk returns a tuple with the ScheduleTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleTrigger

`func (o *Trigger) SetScheduleTrigger(v ScheduleTrigger)`

SetScheduleTrigger sets ScheduleTrigger field to given value.


### GetSecurityTrigger

`func (o *Trigger) GetSecurityTrigger() SecurityTrigger`

GetSecurityTrigger returns the SecurityTrigger field if non-nil, zero value otherwise.

### GetSecurityTriggerOk

`func (o *Trigger) GetSecurityTriggerOk() (*SecurityTrigger, bool)`

GetSecurityTriggerOk returns a tuple with the SecurityTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecurityTrigger

`func (o *Trigger) SetSecurityTrigger(v SecurityTrigger)`

SetSecurityTrigger sets SecurityTrigger field to given value.


### GetSelfServiceTrigger

`func (o *Trigger) GetSelfServiceTrigger() map[string]interface{}`

GetSelfServiceTrigger returns the SelfServiceTrigger field if non-nil, zero value otherwise.

### GetSelfServiceTriggerOk

`func (o *Trigger) GetSelfServiceTriggerOk() (*map[string]interface{}, bool)`

GetSelfServiceTriggerOk returns a tuple with the SelfServiceTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelfServiceTrigger

`func (o *Trigger) SetSelfServiceTrigger(v map[string]interface{})`

SetSelfServiceTrigger sets SelfServiceTrigger field to given value.


### GetSlackTrigger

`func (o *Trigger) GetSlackTrigger() map[string]interface{}`

GetSlackTrigger returns the SlackTrigger field if non-nil, zero value otherwise.

### GetSlackTriggerOk

`func (o *Trigger) GetSlackTriggerOk() (*map[string]interface{}, bool)`

GetSlackTriggerOk returns a tuple with the SlackTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlackTrigger

`func (o *Trigger) SetSlackTrigger(v map[string]interface{})`

SetSlackTrigger sets SlackTrigger field to given value.


### GetSoftwareCatalogTrigger

`func (o *Trigger) GetSoftwareCatalogTrigger() map[string]interface{}`

GetSoftwareCatalogTrigger returns the SoftwareCatalogTrigger field if non-nil, zero value otherwise.

### GetSoftwareCatalogTriggerOk

`func (o *Trigger) GetSoftwareCatalogTriggerOk() (*map[string]interface{}, bool)`

GetSoftwareCatalogTriggerOk returns a tuple with the SoftwareCatalogTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSoftwareCatalogTrigger

`func (o *Trigger) SetSoftwareCatalogTrigger(v map[string]interface{})`

SetSoftwareCatalogTrigger sets SoftwareCatalogTrigger field to given value.


### GetWorkflowTrigger

`func (o *Trigger) GetWorkflowTrigger() map[string]interface{}`

GetWorkflowTrigger returns the WorkflowTrigger field if non-nil, zero value otherwise.

### GetWorkflowTriggerOk

`func (o *Trigger) GetWorkflowTriggerOk() (*map[string]interface{}, bool)`

GetWorkflowTriggerOk returns a tuple with the WorkflowTrigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkflowTrigger

`func (o *Trigger) SetWorkflowTrigger(v map[string]interface{})`

SetWorkflowTrigger sets WorkflowTrigger field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


