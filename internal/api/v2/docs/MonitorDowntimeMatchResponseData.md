# MonitorDowntimeMatchResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MonitorDowntimeMatchResponseAttributes**](MonitorDowntimeMatchResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **NullableString** | The downtime ID. | [optional] 
**Type** | Pointer to [**MonitorDowntimeMatchResourceType**](MonitorDowntimeMatchResourceType.md) |  | [optional] [default to DOWNTIME_MATCH]

## Methods

### NewMonitorDowntimeMatchResponseData

`func NewMonitorDowntimeMatchResponseData() *MonitorDowntimeMatchResponseData`

NewMonitorDowntimeMatchResponseData instantiates a new MonitorDowntimeMatchResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorDowntimeMatchResponseDataWithDefaults

`func NewMonitorDowntimeMatchResponseDataWithDefaults() *MonitorDowntimeMatchResponseData`

NewMonitorDowntimeMatchResponseDataWithDefaults instantiates a new MonitorDowntimeMatchResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MonitorDowntimeMatchResponseData) GetAttributes() MonitorDowntimeMatchResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MonitorDowntimeMatchResponseData) GetAttributesOk() (*MonitorDowntimeMatchResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MonitorDowntimeMatchResponseData) SetAttributes(v MonitorDowntimeMatchResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MonitorDowntimeMatchResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MonitorDowntimeMatchResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MonitorDowntimeMatchResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MonitorDowntimeMatchResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MonitorDowntimeMatchResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *MonitorDowntimeMatchResponseData) SetIdNil(b bool)`

 SetIdNil sets the value for Id to be an explicit nil

### UnsetId
`func (o *MonitorDowntimeMatchResponseData) UnsetId()`

UnsetId ensures that no value is present for Id, not even an explicit nil
### GetType

`func (o *MonitorDowntimeMatchResponseData) GetType() MonitorDowntimeMatchResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorDowntimeMatchResponseData) GetTypeOk() (*MonitorDowntimeMatchResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorDowntimeMatchResponseData) SetType(v MonitorDowntimeMatchResourceType)`

SetType sets Type field to given value.

### HasType

`func (o *MonitorDowntimeMatchResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


