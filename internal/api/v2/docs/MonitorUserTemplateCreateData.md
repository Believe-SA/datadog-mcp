# MonitorUserTemplateCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**MonitorUserTemplateRequestAttributes**](MonitorUserTemplateRequestAttributes.md) |  | 
**Type** | [**MonitorUserTemplateResourceType**](MonitorUserTemplateResourceType.md) |  | [default to MONITOR_USER_TEMPLATE]

## Methods

### NewMonitorUserTemplateCreateData

`func NewMonitorUserTemplateCreateData(attributes MonitorUserTemplateRequestAttributes, type_ MonitorUserTemplateResourceType, ) *MonitorUserTemplateCreateData`

NewMonitorUserTemplateCreateData instantiates a new MonitorUserTemplateCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorUserTemplateCreateDataWithDefaults

`func NewMonitorUserTemplateCreateDataWithDefaults() *MonitorUserTemplateCreateData`

NewMonitorUserTemplateCreateDataWithDefaults instantiates a new MonitorUserTemplateCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MonitorUserTemplateCreateData) GetAttributes() MonitorUserTemplateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MonitorUserTemplateCreateData) GetAttributesOk() (*MonitorUserTemplateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MonitorUserTemplateCreateData) SetAttributes(v MonitorUserTemplateRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *MonitorUserTemplateCreateData) GetType() MonitorUserTemplateResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorUserTemplateCreateData) GetTypeOk() (*MonitorUserTemplateResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorUserTemplateCreateData) SetType(v MonitorUserTemplateResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


