# EntityV3Integrations

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Opsgenie** | Pointer to [**EntityV3DatadogIntegrationOpsgenie**](EntityV3DatadogIntegrationOpsgenie.md) |  | [optional] 
**Pagerduty** | Pointer to [**EntityV3DatadogIntegrationPagerduty**](EntityV3DatadogIntegrationPagerduty.md) |  | [optional] 

## Methods

### NewEntityV3Integrations

`func NewEntityV3Integrations() *EntityV3Integrations`

NewEntityV3Integrations instantiates a new EntityV3Integrations object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3IntegrationsWithDefaults

`func NewEntityV3IntegrationsWithDefaults() *EntityV3Integrations`

NewEntityV3IntegrationsWithDefaults instantiates a new EntityV3Integrations object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOpsgenie

`func (o *EntityV3Integrations) GetOpsgenie() EntityV3DatadogIntegrationOpsgenie`

GetOpsgenie returns the Opsgenie field if non-nil, zero value otherwise.

### GetOpsgenieOk

`func (o *EntityV3Integrations) GetOpsgenieOk() (*EntityV3DatadogIntegrationOpsgenie, bool)`

GetOpsgenieOk returns a tuple with the Opsgenie field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpsgenie

`func (o *EntityV3Integrations) SetOpsgenie(v EntityV3DatadogIntegrationOpsgenie)`

SetOpsgenie sets Opsgenie field to given value.

### HasOpsgenie

`func (o *EntityV3Integrations) HasOpsgenie() bool`

HasOpsgenie returns a boolean if a field has been set.

### GetPagerduty

`func (o *EntityV3Integrations) GetPagerduty() EntityV3DatadogIntegrationPagerduty`

GetPagerduty returns the Pagerduty field if non-nil, zero value otherwise.

### GetPagerdutyOk

`func (o *EntityV3Integrations) GetPagerdutyOk() (*EntityV3DatadogIntegrationPagerduty, bool)`

GetPagerdutyOk returns a tuple with the Pagerduty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagerduty

`func (o *EntityV3Integrations) SetPagerduty(v EntityV3DatadogIntegrationPagerduty)`

SetPagerduty sets Pagerduty field to given value.

### HasPagerduty

`func (o *EntityV3Integrations) HasPagerduty() bool`

HasPagerduty returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


