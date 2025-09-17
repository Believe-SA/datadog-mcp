# RetentionFilterUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RetentionFilterUpdateAttributes**](RetentionFilterUpdateAttributes.md) |  | 
**Id** | **string** | The ID of the retention filter. | 
**Type** | [**ApmRetentionFilterType**](ApmRetentionFilterType.md) |  | [default to apm_retention_filter]

## Methods

### NewRetentionFilterUpdateData

`func NewRetentionFilterUpdateData(attributes RetentionFilterUpdateAttributes, id string, type_ ApmRetentionFilterType, ) *RetentionFilterUpdateData`

NewRetentionFilterUpdateData instantiates a new RetentionFilterUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRetentionFilterUpdateDataWithDefaults

`func NewRetentionFilterUpdateDataWithDefaults() *RetentionFilterUpdateData`

NewRetentionFilterUpdateDataWithDefaults instantiates a new RetentionFilterUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RetentionFilterUpdateData) GetAttributes() RetentionFilterUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RetentionFilterUpdateData) GetAttributesOk() (*RetentionFilterUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RetentionFilterUpdateData) SetAttributes(v RetentionFilterUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *RetentionFilterUpdateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RetentionFilterUpdateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RetentionFilterUpdateData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RetentionFilterUpdateData) GetType() ApmRetentionFilterType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RetentionFilterUpdateData) GetTypeOk() (*ApmRetentionFilterType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RetentionFilterUpdateData) SetType(v ApmRetentionFilterType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


