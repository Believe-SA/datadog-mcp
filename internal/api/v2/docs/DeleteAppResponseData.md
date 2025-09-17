# DeleteAppResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the deleted app. | 
**Type** | [**AppDefinitionType**](AppDefinitionType.md) |  | [default to APPDEFINITIONS]

## Methods

### NewDeleteAppResponseData

`func NewDeleteAppResponseData(id string, type_ AppDefinitionType, ) *DeleteAppResponseData`

NewDeleteAppResponseData instantiates a new DeleteAppResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteAppResponseDataWithDefaults

`func NewDeleteAppResponseDataWithDefaults() *DeleteAppResponseData`

NewDeleteAppResponseDataWithDefaults instantiates a new DeleteAppResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DeleteAppResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DeleteAppResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DeleteAppResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *DeleteAppResponseData) GetType() AppDefinitionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DeleteAppResponseData) GetTypeOk() (*AppDefinitionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DeleteAppResponseData) SetType(v AppDefinitionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


