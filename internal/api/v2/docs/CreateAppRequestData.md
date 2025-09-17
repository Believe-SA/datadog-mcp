# CreateAppRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CreateAppRequestDataAttributes**](CreateAppRequestDataAttributes.md) |  | [optional] 
**Type** | [**AppDefinitionType**](AppDefinitionType.md) |  | [default to APPDEFINITIONS]

## Methods

### NewCreateAppRequestData

`func NewCreateAppRequestData(type_ AppDefinitionType, ) *CreateAppRequestData`

NewCreateAppRequestData instantiates a new CreateAppRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateAppRequestDataWithDefaults

`func NewCreateAppRequestDataWithDefaults() *CreateAppRequestData`

NewCreateAppRequestDataWithDefaults instantiates a new CreateAppRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CreateAppRequestData) GetAttributes() CreateAppRequestDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CreateAppRequestData) GetAttributesOk() (*CreateAppRequestDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CreateAppRequestData) SetAttributes(v CreateAppRequestDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CreateAppRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *CreateAppRequestData) GetType() AppDefinitionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreateAppRequestData) GetTypeOk() (*AppDefinitionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreateAppRequestData) SetType(v AppDefinitionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


