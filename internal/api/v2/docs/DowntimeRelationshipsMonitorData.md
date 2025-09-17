# DowntimeRelationshipsMonitorData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Monitor ID of the downtime. | [optional] 
**Type** | Pointer to [**DowntimeIncludedMonitorType**](DowntimeIncludedMonitorType.md) |  | [optional] [default to MONITORS]

## Methods

### NewDowntimeRelationshipsMonitorData

`func NewDowntimeRelationshipsMonitorData() *DowntimeRelationshipsMonitorData`

NewDowntimeRelationshipsMonitorData instantiates a new DowntimeRelationshipsMonitorData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeRelationshipsMonitorDataWithDefaults

`func NewDowntimeRelationshipsMonitorDataWithDefaults() *DowntimeRelationshipsMonitorData`

NewDowntimeRelationshipsMonitorDataWithDefaults instantiates a new DowntimeRelationshipsMonitorData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DowntimeRelationshipsMonitorData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DowntimeRelationshipsMonitorData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DowntimeRelationshipsMonitorData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DowntimeRelationshipsMonitorData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *DowntimeRelationshipsMonitorData) GetType() DowntimeIncludedMonitorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DowntimeRelationshipsMonitorData) GetTypeOk() (*DowntimeIncludedMonitorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DowntimeRelationshipsMonitorData) SetType(v DowntimeIncludedMonitorType)`

SetType sets Type field to given value.

### HasType

`func (o *DowntimeRelationshipsMonitorData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


