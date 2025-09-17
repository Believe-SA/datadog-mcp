# ServiceDefinitionV2Integrations

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Opsgenie** | Pointer to [**ServiceDefinitionV2Opsgenie**](ServiceDefinitionV2Opsgenie.md) |  | [optional] 
**Pagerduty** | Pointer to **string** | PagerDuty service URL for the service. | [optional] 

## Methods

### NewServiceDefinitionV2Integrations

`func NewServiceDefinitionV2Integrations() *ServiceDefinitionV2Integrations`

NewServiceDefinitionV2Integrations instantiates a new ServiceDefinitionV2Integrations object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2IntegrationsWithDefaults

`func NewServiceDefinitionV2IntegrationsWithDefaults() *ServiceDefinitionV2Integrations`

NewServiceDefinitionV2IntegrationsWithDefaults instantiates a new ServiceDefinitionV2Integrations object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOpsgenie

`func (o *ServiceDefinitionV2Integrations) GetOpsgenie() ServiceDefinitionV2Opsgenie`

GetOpsgenie returns the Opsgenie field if non-nil, zero value otherwise.

### GetOpsgenieOk

`func (o *ServiceDefinitionV2Integrations) GetOpsgenieOk() (*ServiceDefinitionV2Opsgenie, bool)`

GetOpsgenieOk returns a tuple with the Opsgenie field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpsgenie

`func (o *ServiceDefinitionV2Integrations) SetOpsgenie(v ServiceDefinitionV2Opsgenie)`

SetOpsgenie sets Opsgenie field to given value.

### HasOpsgenie

`func (o *ServiceDefinitionV2Integrations) HasOpsgenie() bool`

HasOpsgenie returns a boolean if a field has been set.

### GetPagerduty

`func (o *ServiceDefinitionV2Integrations) GetPagerduty() string`

GetPagerduty returns the Pagerduty field if non-nil, zero value otherwise.

### GetPagerdutyOk

`func (o *ServiceDefinitionV2Integrations) GetPagerdutyOk() (*string, bool)`

GetPagerdutyOk returns a tuple with the Pagerduty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagerduty

`func (o *ServiceDefinitionV2Integrations) SetPagerduty(v string)`

SetPagerduty sets Pagerduty field to given value.

### HasPagerduty

`func (o *ServiceDefinitionV2Integrations) HasPagerduty() bool`

HasPagerduty returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


