# AppKeyRegistrationData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The app key registration identifier | [optional] [readonly] 
**Type** | [**AppKeyRegistrationDataType**](AppKeyRegistrationDataType.md) |  | 

## Methods

### NewAppKeyRegistrationData

`func NewAppKeyRegistrationData(type_ AppKeyRegistrationDataType, ) *AppKeyRegistrationData`

NewAppKeyRegistrationData instantiates a new AppKeyRegistrationData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppKeyRegistrationDataWithDefaults

`func NewAppKeyRegistrationDataWithDefaults() *AppKeyRegistrationData`

NewAppKeyRegistrationDataWithDefaults instantiates a new AppKeyRegistrationData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AppKeyRegistrationData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AppKeyRegistrationData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AppKeyRegistrationData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AppKeyRegistrationData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *AppKeyRegistrationData) GetType() AppKeyRegistrationDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AppKeyRegistrationData) GetTypeOk() (*AppKeyRegistrationDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AppKeyRegistrationData) SetType(v AppKeyRegistrationDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


