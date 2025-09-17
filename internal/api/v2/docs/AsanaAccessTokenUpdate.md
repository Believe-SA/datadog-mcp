# AsanaAccessTokenUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccessToken** | Pointer to **string** | The &#x60;AsanaAccessTokenUpdate&#x60; &#x60;access_token&#x60;. | [optional] 
**Type** | [**AsanaAccessTokenType**](AsanaAccessTokenType.md) |  | 

## Methods

### NewAsanaAccessTokenUpdate

`func NewAsanaAccessTokenUpdate(type_ AsanaAccessTokenType, ) *AsanaAccessTokenUpdate`

NewAsanaAccessTokenUpdate instantiates a new AsanaAccessTokenUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAsanaAccessTokenUpdateWithDefaults

`func NewAsanaAccessTokenUpdateWithDefaults() *AsanaAccessTokenUpdate`

NewAsanaAccessTokenUpdateWithDefaults instantiates a new AsanaAccessTokenUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessToken

`func (o *AsanaAccessTokenUpdate) GetAccessToken() string`

GetAccessToken returns the AccessToken field if non-nil, zero value otherwise.

### GetAccessTokenOk

`func (o *AsanaAccessTokenUpdate) GetAccessTokenOk() (*string, bool)`

GetAccessTokenOk returns a tuple with the AccessToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessToken

`func (o *AsanaAccessTokenUpdate) SetAccessToken(v string)`

SetAccessToken sets AccessToken field to given value.

### HasAccessToken

`func (o *AsanaAccessTokenUpdate) HasAccessToken() bool`

HasAccessToken returns a boolean if a field has been set.

### GetType

`func (o *AsanaAccessTokenUpdate) GetType() AsanaAccessTokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AsanaAccessTokenUpdate) GetTypeOk() (*AsanaAccessTokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AsanaAccessTokenUpdate) SetType(v AsanaAccessTokenType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


