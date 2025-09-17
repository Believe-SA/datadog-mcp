# RumRetentionFilterData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**RumRetentionFilterAttributes**](RumRetentionFilterAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | ID of retention filter in UUID. | [optional] 
**Type** | Pointer to [**RumRetentionFilterType**](RumRetentionFilterType.md) |  | [optional] [default to RETENTION_FILTERS]

## Methods

### NewRumRetentionFilterData

`func NewRumRetentionFilterData() *RumRetentionFilterData`

NewRumRetentionFilterData instantiates a new RumRetentionFilterData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumRetentionFilterDataWithDefaults

`func NewRumRetentionFilterDataWithDefaults() *RumRetentionFilterData`

NewRumRetentionFilterDataWithDefaults instantiates a new RumRetentionFilterData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RumRetentionFilterData) GetAttributes() RumRetentionFilterAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RumRetentionFilterData) GetAttributesOk() (*RumRetentionFilterAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RumRetentionFilterData) SetAttributes(v RumRetentionFilterAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *RumRetentionFilterData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *RumRetentionFilterData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RumRetentionFilterData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RumRetentionFilterData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RumRetentionFilterData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *RumRetentionFilterData) GetType() RumRetentionFilterType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RumRetentionFilterData) GetTypeOk() (*RumRetentionFilterType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RumRetentionFilterData) SetType(v RumRetentionFilterType)`

SetType sets Type field to given value.

### HasType

`func (o *RumRetentionFilterData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


