# GetAppResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**GetAppResponseDataAttributes**](GetAppResponseDataAttributes.md) |  | 
**Id** | **string** | The ID of the app. | 
**Type** | [**AppDefinitionType**](AppDefinitionType.md) |  | [default to APPDEFINITIONS]

## Methods

### NewGetAppResponseData

`func NewGetAppResponseData(attributes GetAppResponseDataAttributes, id string, type_ AppDefinitionType, ) *GetAppResponseData`

NewGetAppResponseData instantiates a new GetAppResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAppResponseDataWithDefaults

`func NewGetAppResponseDataWithDefaults() *GetAppResponseData`

NewGetAppResponseDataWithDefaults instantiates a new GetAppResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *GetAppResponseData) GetAttributes() GetAppResponseDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *GetAppResponseData) GetAttributesOk() (*GetAppResponseDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *GetAppResponseData) SetAttributes(v GetAppResponseDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *GetAppResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GetAppResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GetAppResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *GetAppResponseData) GetType() AppDefinitionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GetAppResponseData) GetTypeOk() (*AppDefinitionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GetAppResponseData) SetType(v AppDefinitionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


