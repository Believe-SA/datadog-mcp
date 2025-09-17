# MonitorUserTemplateUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**MonitorUserTemplateRequestAttributes**](MonitorUserTemplateRequestAttributes.md) |  | 
**Id** | **string** | The unique identifier. | 
**Type** | [**MonitorUserTemplateResourceType**](MonitorUserTemplateResourceType.md) |  | [default to MONITOR_USER_TEMPLATE]

## Methods

### NewMonitorUserTemplateUpdateData

`func NewMonitorUserTemplateUpdateData(attributes MonitorUserTemplateRequestAttributes, id string, type_ MonitorUserTemplateResourceType, ) *MonitorUserTemplateUpdateData`

NewMonitorUserTemplateUpdateData instantiates a new MonitorUserTemplateUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorUserTemplateUpdateDataWithDefaults

`func NewMonitorUserTemplateUpdateDataWithDefaults() *MonitorUserTemplateUpdateData`

NewMonitorUserTemplateUpdateDataWithDefaults instantiates a new MonitorUserTemplateUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MonitorUserTemplateUpdateData) GetAttributes() MonitorUserTemplateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MonitorUserTemplateUpdateData) GetAttributesOk() (*MonitorUserTemplateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MonitorUserTemplateUpdateData) SetAttributes(v MonitorUserTemplateRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *MonitorUserTemplateUpdateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MonitorUserTemplateUpdateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MonitorUserTemplateUpdateData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *MonitorUserTemplateUpdateData) GetType() MonitorUserTemplateResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorUserTemplateUpdateData) GetTypeOk() (*MonitorUserTemplateResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorUserTemplateUpdateData) SetType(v MonitorUserTemplateResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


