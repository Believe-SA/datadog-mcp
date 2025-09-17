# AwsScanOptionsData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**AwsScanOptionsAttributes**](AwsScanOptionsAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the AWS account. | [optional] 
**Type** | Pointer to [**AwsScanOptionsType**](AwsScanOptionsType.md) |  | [optional] [default to AWS_SCAN_OPTIONS]

## Methods

### NewAwsScanOptionsData

`func NewAwsScanOptionsData() *AwsScanOptionsData`

NewAwsScanOptionsData instantiates a new AwsScanOptionsData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsScanOptionsDataWithDefaults

`func NewAwsScanOptionsDataWithDefaults() *AwsScanOptionsData`

NewAwsScanOptionsDataWithDefaults instantiates a new AwsScanOptionsData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AwsScanOptionsData) GetAttributes() AwsScanOptionsAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AwsScanOptionsData) GetAttributesOk() (*AwsScanOptionsAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AwsScanOptionsData) SetAttributes(v AwsScanOptionsAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *AwsScanOptionsData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *AwsScanOptionsData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AwsScanOptionsData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AwsScanOptionsData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AwsScanOptionsData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *AwsScanOptionsData) GetType() AwsScanOptionsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AwsScanOptionsData) GetTypeOk() (*AwsScanOptionsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AwsScanOptionsData) SetType(v AwsScanOptionsType)`

SetType sets Type field to given value.

### HasType

`func (o *AwsScanOptionsData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


