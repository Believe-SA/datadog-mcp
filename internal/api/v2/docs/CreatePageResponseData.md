# CreatePageResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique ID of the created page. | [optional] 
**Type** | [**CreatePageResponseDataType**](CreatePageResponseDataType.md) |  | [default to PAGES]

## Methods

### NewCreatePageResponseData

`func NewCreatePageResponseData(type_ CreatePageResponseDataType, ) *CreatePageResponseData`

NewCreatePageResponseData instantiates a new CreatePageResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreatePageResponseDataWithDefaults

`func NewCreatePageResponseDataWithDefaults() *CreatePageResponseData`

NewCreatePageResponseDataWithDefaults instantiates a new CreatePageResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CreatePageResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CreatePageResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CreatePageResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CreatePageResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CreatePageResponseData) GetType() CreatePageResponseDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreatePageResponseData) GetTypeOk() (*CreatePageResponseDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreatePageResponseData) SetType(v CreatePageResponseDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


