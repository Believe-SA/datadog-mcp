# UpdateAppResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**UpdateAppResponseDataAttributes**](UpdateAppResponseDataAttributes.md) |  | 
**Id** | **string** | The ID of the updated app. | 
**Type** | [**AppDefinitionType**](AppDefinitionType.md) |  | [default to APPDEFINITIONS]

## Methods

### NewUpdateAppResponseData

`func NewUpdateAppResponseData(attributes UpdateAppResponseDataAttributes, id string, type_ AppDefinitionType, ) *UpdateAppResponseData`

NewUpdateAppResponseData instantiates a new UpdateAppResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateAppResponseDataWithDefaults

`func NewUpdateAppResponseDataWithDefaults() *UpdateAppResponseData`

NewUpdateAppResponseDataWithDefaults instantiates a new UpdateAppResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UpdateAppResponseData) GetAttributes() UpdateAppResponseDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UpdateAppResponseData) GetAttributesOk() (*UpdateAppResponseDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UpdateAppResponseData) SetAttributes(v UpdateAppResponseDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *UpdateAppResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpdateAppResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpdateAppResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *UpdateAppResponseData) GetType() AppDefinitionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UpdateAppResponseData) GetTypeOk() (*AppDefinitionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UpdateAppResponseData) SetType(v AppDefinitionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


