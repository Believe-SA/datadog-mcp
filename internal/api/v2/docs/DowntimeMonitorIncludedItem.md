# DowntimeMonitorIncludedItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**DowntimeMonitorIncludedAttributes**](DowntimeMonitorIncludedAttributes.md) |  | [optional] 
**Id** | Pointer to **int64** | ID of the monitor identified by the downtime. | [optional] 
**Type** | Pointer to [**DowntimeIncludedMonitorType**](DowntimeIncludedMonitorType.md) |  | [optional] [default to MONITORS]

## Methods

### NewDowntimeMonitorIncludedItem

`func NewDowntimeMonitorIncludedItem() *DowntimeMonitorIncludedItem`

NewDowntimeMonitorIncludedItem instantiates a new DowntimeMonitorIncludedItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeMonitorIncludedItemWithDefaults

`func NewDowntimeMonitorIncludedItemWithDefaults() *DowntimeMonitorIncludedItem`

NewDowntimeMonitorIncludedItemWithDefaults instantiates a new DowntimeMonitorIncludedItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DowntimeMonitorIncludedItem) GetAttributes() DowntimeMonitorIncludedAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DowntimeMonitorIncludedItem) GetAttributesOk() (*DowntimeMonitorIncludedAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DowntimeMonitorIncludedItem) SetAttributes(v DowntimeMonitorIncludedAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *DowntimeMonitorIncludedItem) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *DowntimeMonitorIncludedItem) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DowntimeMonitorIncludedItem) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DowntimeMonitorIncludedItem) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *DowntimeMonitorIncludedItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *DowntimeMonitorIncludedItem) GetType() DowntimeIncludedMonitorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DowntimeMonitorIncludedItem) GetTypeOk() (*DowntimeIncludedMonitorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DowntimeMonitorIncludedItem) SetType(v DowntimeIncludedMonitorType)`

SetType sets Type field to given value.

### HasType

`func (o *DowntimeMonitorIncludedItem) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


