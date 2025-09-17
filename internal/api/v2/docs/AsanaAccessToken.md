# AsanaAccessToken

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccessToken** | **string** | The &#x60;AsanaAccessToken&#x60; &#x60;access_token&#x60;. | 
**Type** | [**AsanaAccessTokenType**](AsanaAccessTokenType.md) |  | 

## Methods

### NewAsanaAccessToken

`func NewAsanaAccessToken(accessToken string, type_ AsanaAccessTokenType, ) *AsanaAccessToken`

NewAsanaAccessToken instantiates a new AsanaAccessToken object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAsanaAccessTokenWithDefaults

`func NewAsanaAccessTokenWithDefaults() *AsanaAccessToken`

NewAsanaAccessTokenWithDefaults instantiates a new AsanaAccessToken object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessToken

`func (o *AsanaAccessToken) GetAccessToken() string`

GetAccessToken returns the AccessToken field if non-nil, zero value otherwise.

### GetAccessTokenOk

`func (o *AsanaAccessToken) GetAccessTokenOk() (*string, bool)`

GetAccessTokenOk returns a tuple with the AccessToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessToken

`func (o *AsanaAccessToken) SetAccessToken(v string)`

SetAccessToken sets AccessToken field to given value.


### GetType

`func (o *AsanaAccessToken) GetType() AsanaAccessTokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AsanaAccessToken) GetTypeOk() (*AsanaAccessTokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AsanaAccessToken) SetType(v AsanaAccessTokenType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


