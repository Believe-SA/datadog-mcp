# RumRetentionFilterCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RumRetentionFilterCreateAttributes**](RumRetentionFilterCreateAttributes.md) |  | 
**Type** | [**RumRetentionFilterType**](RumRetentionFilterType.md) |  | [default to RETENTION_FILTERS]

## Methods

### NewRumRetentionFilterCreateData

`func NewRumRetentionFilterCreateData(attributes RumRetentionFilterCreateAttributes, type_ RumRetentionFilterType, ) *RumRetentionFilterCreateData`

NewRumRetentionFilterCreateData instantiates a new RumRetentionFilterCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumRetentionFilterCreateDataWithDefaults

`func NewRumRetentionFilterCreateDataWithDefaults() *RumRetentionFilterCreateData`

NewRumRetentionFilterCreateDataWithDefaults instantiates a new RumRetentionFilterCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RumRetentionFilterCreateData) GetAttributes() RumRetentionFilterCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RumRetentionFilterCreateData) GetAttributesOk() (*RumRetentionFilterCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RumRetentionFilterCreateData) SetAttributes(v RumRetentionFilterCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *RumRetentionFilterCreateData) GetType() RumRetentionFilterType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RumRetentionFilterCreateData) GetTypeOk() (*RumRetentionFilterType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RumRetentionFilterCreateData) SetType(v RumRetentionFilterType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


