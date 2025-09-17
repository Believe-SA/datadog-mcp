# RumRetentionFilterUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RumRetentionFilterUpdateAttributes**](RumRetentionFilterUpdateAttributes.md) |  | 
**Id** | **string** | ID of retention filter in UUID. | 
**Type** | [**RumRetentionFilterType**](RumRetentionFilterType.md) |  | [default to RETENTION_FILTERS]

## Methods

### NewRumRetentionFilterUpdateData

`func NewRumRetentionFilterUpdateData(attributes RumRetentionFilterUpdateAttributes, id string, type_ RumRetentionFilterType, ) *RumRetentionFilterUpdateData`

NewRumRetentionFilterUpdateData instantiates a new RumRetentionFilterUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumRetentionFilterUpdateDataWithDefaults

`func NewRumRetentionFilterUpdateDataWithDefaults() *RumRetentionFilterUpdateData`

NewRumRetentionFilterUpdateDataWithDefaults instantiates a new RumRetentionFilterUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RumRetentionFilterUpdateData) GetAttributes() RumRetentionFilterUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RumRetentionFilterUpdateData) GetAttributesOk() (*RumRetentionFilterUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RumRetentionFilterUpdateData) SetAttributes(v RumRetentionFilterUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *RumRetentionFilterUpdateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RumRetentionFilterUpdateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RumRetentionFilterUpdateData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RumRetentionFilterUpdateData) GetType() RumRetentionFilterType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RumRetentionFilterUpdateData) GetTypeOk() (*RumRetentionFilterType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RumRetentionFilterUpdateData) SetType(v RumRetentionFilterType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


