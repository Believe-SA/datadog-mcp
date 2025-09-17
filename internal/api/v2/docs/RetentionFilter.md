# RetentionFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**RetentionFilterAttributes**](RetentionFilterAttributes.md) |  | 
**Id** | **string** | The ID of the retention filter. | 
**Type** | [**ApmRetentionFilterType**](ApmRetentionFilterType.md) |  | [default to apm_retention_filter]

## Methods

### NewRetentionFilter

`func NewRetentionFilter(attributes RetentionFilterAttributes, id string, type_ ApmRetentionFilterType, ) *RetentionFilter`

NewRetentionFilter instantiates a new RetentionFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRetentionFilterWithDefaults

`func NewRetentionFilterWithDefaults() *RetentionFilter`

NewRetentionFilterWithDefaults instantiates a new RetentionFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RetentionFilter) GetAttributes() RetentionFilterAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RetentionFilter) GetAttributesOk() (*RetentionFilterAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RetentionFilter) SetAttributes(v RetentionFilterAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *RetentionFilter) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RetentionFilter) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RetentionFilter) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RetentionFilter) GetType() ApmRetentionFilterType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RetentionFilter) GetTypeOk() (*ApmRetentionFilterType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RetentionFilter) SetType(v ApmRetentionFilterType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


