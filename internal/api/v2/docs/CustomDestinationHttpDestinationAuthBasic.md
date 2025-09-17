# CustomDestinationHttpDestinationAuthBasic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Password** | **string** | The password of the authentication. This field is not returned by the API. | 
**Type** | [**CustomDestinationHttpDestinationAuthBasicType**](CustomDestinationHttpDestinationAuthBasicType.md) |  | [default to BASIC]
**Username** | **string** | The username of the authentication. This field is not returned by the API. | 

## Methods

### NewCustomDestinationHttpDestinationAuthBasic

`func NewCustomDestinationHttpDestinationAuthBasic(password string, type_ CustomDestinationHttpDestinationAuthBasicType, username string, ) *CustomDestinationHttpDestinationAuthBasic`

NewCustomDestinationHttpDestinationAuthBasic instantiates a new CustomDestinationHttpDestinationAuthBasic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationHttpDestinationAuthBasicWithDefaults

`func NewCustomDestinationHttpDestinationAuthBasicWithDefaults() *CustomDestinationHttpDestinationAuthBasic`

NewCustomDestinationHttpDestinationAuthBasicWithDefaults instantiates a new CustomDestinationHttpDestinationAuthBasic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPassword

`func (o *CustomDestinationHttpDestinationAuthBasic) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *CustomDestinationHttpDestinationAuthBasic) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *CustomDestinationHttpDestinationAuthBasic) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetType

`func (o *CustomDestinationHttpDestinationAuthBasic) GetType() CustomDestinationHttpDestinationAuthBasicType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationHttpDestinationAuthBasic) GetTypeOk() (*CustomDestinationHttpDestinationAuthBasicType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationHttpDestinationAuthBasic) SetType(v CustomDestinationHttpDestinationAuthBasicType)`

SetType sets Type field to given value.


### GetUsername

`func (o *CustomDestinationHttpDestinationAuthBasic) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *CustomDestinationHttpDestinationAuthBasic) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *CustomDestinationHttpDestinationAuthBasic) SetUsername(v string)`

SetUsername sets Username field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


