# ServiceNowBasicAuth

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Instance** | **string** | The &#x60;ServiceNowBasicAuth&#x60; &#x60;instance&#x60;. | 
**Password** | **string** | The &#x60;ServiceNowBasicAuth&#x60; &#x60;password&#x60;. | 
**Type** | [**ServiceNowBasicAuthType**](ServiceNowBasicAuthType.md) |  | 
**Username** | **string** | The &#x60;ServiceNowBasicAuth&#x60; &#x60;username&#x60;. | 

## Methods

### NewServiceNowBasicAuth

`func NewServiceNowBasicAuth(instance string, password string, type_ ServiceNowBasicAuthType, username string, ) *ServiceNowBasicAuth`

NewServiceNowBasicAuth instantiates a new ServiceNowBasicAuth object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceNowBasicAuthWithDefaults

`func NewServiceNowBasicAuthWithDefaults() *ServiceNowBasicAuth`

NewServiceNowBasicAuthWithDefaults instantiates a new ServiceNowBasicAuth object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInstance

`func (o *ServiceNowBasicAuth) GetInstance() string`

GetInstance returns the Instance field if non-nil, zero value otherwise.

### GetInstanceOk

`func (o *ServiceNowBasicAuth) GetInstanceOk() (*string, bool)`

GetInstanceOk returns a tuple with the Instance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstance

`func (o *ServiceNowBasicAuth) SetInstance(v string)`

SetInstance sets Instance field to given value.


### GetPassword

`func (o *ServiceNowBasicAuth) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *ServiceNowBasicAuth) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *ServiceNowBasicAuth) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetType

`func (o *ServiceNowBasicAuth) GetType() ServiceNowBasicAuthType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceNowBasicAuth) GetTypeOk() (*ServiceNowBasicAuthType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceNowBasicAuth) SetType(v ServiceNowBasicAuthType)`

SetType sets Type field to given value.


### GetUsername

`func (o *ServiceNowBasicAuth) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *ServiceNowBasicAuth) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *ServiceNowBasicAuth) SetUsername(v string)`

SetUsername sets Username field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


