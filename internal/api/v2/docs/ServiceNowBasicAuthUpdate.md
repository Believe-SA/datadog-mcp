# ServiceNowBasicAuthUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Instance** | Pointer to **string** | The &#x60;ServiceNowBasicAuthUpdate&#x60; &#x60;instance&#x60;. | [optional] 
**Password** | Pointer to **string** | The &#x60;ServiceNowBasicAuthUpdate&#x60; &#x60;password&#x60;. | [optional] 
**Type** | [**ServiceNowBasicAuthType**](ServiceNowBasicAuthType.md) |  | 
**Username** | Pointer to **string** | The &#x60;ServiceNowBasicAuthUpdate&#x60; &#x60;username&#x60;. | [optional] 

## Methods

### NewServiceNowBasicAuthUpdate

`func NewServiceNowBasicAuthUpdate(type_ ServiceNowBasicAuthType, ) *ServiceNowBasicAuthUpdate`

NewServiceNowBasicAuthUpdate instantiates a new ServiceNowBasicAuthUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceNowBasicAuthUpdateWithDefaults

`func NewServiceNowBasicAuthUpdateWithDefaults() *ServiceNowBasicAuthUpdate`

NewServiceNowBasicAuthUpdateWithDefaults instantiates a new ServiceNowBasicAuthUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInstance

`func (o *ServiceNowBasicAuthUpdate) GetInstance() string`

GetInstance returns the Instance field if non-nil, zero value otherwise.

### GetInstanceOk

`func (o *ServiceNowBasicAuthUpdate) GetInstanceOk() (*string, bool)`

GetInstanceOk returns a tuple with the Instance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstance

`func (o *ServiceNowBasicAuthUpdate) SetInstance(v string)`

SetInstance sets Instance field to given value.

### HasInstance

`func (o *ServiceNowBasicAuthUpdate) HasInstance() bool`

HasInstance returns a boolean if a field has been set.

### GetPassword

`func (o *ServiceNowBasicAuthUpdate) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *ServiceNowBasicAuthUpdate) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *ServiceNowBasicAuthUpdate) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *ServiceNowBasicAuthUpdate) HasPassword() bool`

HasPassword returns a boolean if a field has been set.

### GetType

`func (o *ServiceNowBasicAuthUpdate) GetType() ServiceNowBasicAuthType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceNowBasicAuthUpdate) GetTypeOk() (*ServiceNowBasicAuthType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceNowBasicAuthUpdate) SetType(v ServiceNowBasicAuthType)`

SetType sets Type field to given value.


### GetUsername

`func (o *ServiceNowBasicAuthUpdate) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *ServiceNowBasicAuthUpdate) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *ServiceNowBasicAuthUpdate) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *ServiceNowBasicAuthUpdate) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


