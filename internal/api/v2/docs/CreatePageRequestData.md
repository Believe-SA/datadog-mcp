# CreatePageRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CreatePageRequestDataAttributes**](CreatePageRequestDataAttributes.md) |  | [optional] 
**Type** | [**CreatePageRequestDataType**](CreatePageRequestDataType.md) |  | [default to PAGES]

## Methods

### NewCreatePageRequestData

`func NewCreatePageRequestData(type_ CreatePageRequestDataType, ) *CreatePageRequestData`

NewCreatePageRequestData instantiates a new CreatePageRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreatePageRequestDataWithDefaults

`func NewCreatePageRequestDataWithDefaults() *CreatePageRequestData`

NewCreatePageRequestDataWithDefaults instantiates a new CreatePageRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CreatePageRequestData) GetAttributes() CreatePageRequestDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CreatePageRequestData) GetAttributesOk() (*CreatePageRequestDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CreatePageRequestData) SetAttributes(v CreatePageRequestDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CreatePageRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *CreatePageRequestData) GetType() CreatePageRequestDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreatePageRequestData) GetTypeOk() (*CreatePageRequestDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreatePageRequestData) SetType(v CreatePageRequestDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


