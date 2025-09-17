# RetentionFilterAll

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RetentionFilterAllAttributes**](RetentionFilterAllAttributes.md) |  | 
**Id** | **string** | The ID of the retention filter. | 
**Type** | [**ApmRetentionFilterType**](ApmRetentionFilterType.md) |  | [default to apm_retention_filter]

## Methods

### NewRetentionFilterAll

`func NewRetentionFilterAll(attributes RetentionFilterAllAttributes, id string, type_ ApmRetentionFilterType, ) *RetentionFilterAll`

NewRetentionFilterAll instantiates a new RetentionFilterAll object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRetentionFilterAllWithDefaults

`func NewRetentionFilterAllWithDefaults() *RetentionFilterAll`

NewRetentionFilterAllWithDefaults instantiates a new RetentionFilterAll object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RetentionFilterAll) GetAttributes() RetentionFilterAllAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RetentionFilterAll) GetAttributesOk() (*RetentionFilterAllAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RetentionFilterAll) SetAttributes(v RetentionFilterAllAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *RetentionFilterAll) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RetentionFilterAll) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RetentionFilterAll) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RetentionFilterAll) GetType() ApmRetentionFilterType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RetentionFilterAll) GetTypeOk() (*ApmRetentionFilterType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RetentionFilterAll) SetType(v ApmRetentionFilterType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


