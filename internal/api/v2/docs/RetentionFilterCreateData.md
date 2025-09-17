# RetentionFilterCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RetentionFilterCreateAttributes**](RetentionFilterCreateAttributes.md) |  | 
**Type** | [**ApmRetentionFilterType**](ApmRetentionFilterType.md) |  | [default to apm_retention_filter]

## Methods

### NewRetentionFilterCreateData

`func NewRetentionFilterCreateData(attributes RetentionFilterCreateAttributes, type_ ApmRetentionFilterType, ) *RetentionFilterCreateData`

NewRetentionFilterCreateData instantiates a new RetentionFilterCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRetentionFilterCreateDataWithDefaults

`func NewRetentionFilterCreateDataWithDefaults() *RetentionFilterCreateData`

NewRetentionFilterCreateDataWithDefaults instantiates a new RetentionFilterCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RetentionFilterCreateData) GetAttributes() RetentionFilterCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RetentionFilterCreateData) GetAttributesOk() (*RetentionFilterCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RetentionFilterCreateData) SetAttributes(v RetentionFilterCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *RetentionFilterCreateData) GetType() ApmRetentionFilterType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RetentionFilterCreateData) GetTypeOk() (*ApmRetentionFilterType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RetentionFilterCreateData) SetType(v ApmRetentionFilterType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


