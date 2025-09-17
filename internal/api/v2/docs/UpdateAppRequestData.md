# UpdateAppRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**UpdateAppRequestDataAttributes**](UpdateAppRequestDataAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the app to update. The app ID must match the ID in the URL path. | [optional] 
**Type** | [**AppDefinitionType**](AppDefinitionType.md) |  | [default to APPDEFINITIONS]

## Methods

### NewUpdateAppRequestData

`func NewUpdateAppRequestData(type_ AppDefinitionType, ) *UpdateAppRequestData`

NewUpdateAppRequestData instantiates a new UpdateAppRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateAppRequestDataWithDefaults

`func NewUpdateAppRequestDataWithDefaults() *UpdateAppRequestData`

NewUpdateAppRequestDataWithDefaults instantiates a new UpdateAppRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UpdateAppRequestData) GetAttributes() UpdateAppRequestDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UpdateAppRequestData) GetAttributesOk() (*UpdateAppRequestDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UpdateAppRequestData) SetAttributes(v UpdateAppRequestDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *UpdateAppRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *UpdateAppRequestData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpdateAppRequestData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpdateAppRequestData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UpdateAppRequestData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *UpdateAppRequestData) GetType() AppDefinitionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UpdateAppRequestData) GetTypeOk() (*AppDefinitionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UpdateAppRequestData) SetType(v AppDefinitionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


