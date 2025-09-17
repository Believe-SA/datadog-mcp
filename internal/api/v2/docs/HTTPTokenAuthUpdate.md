# HTTPTokenAuthUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Body** | Pointer to [**HTTPBody**](HTTPBody.md) |  | [optional] 
**Headers** | Pointer to [**[]HTTPHeaderUpdate**](HTTPHeaderUpdate.md) | The &#x60;HTTPTokenAuthUpdate&#x60; &#x60;headers&#x60;. | [optional] 
**Tokens** | Pointer to [**[]HTTPTokenUpdate**](HTTPTokenUpdate.md) | The &#x60;HTTPTokenAuthUpdate&#x60; &#x60;tokens&#x60;. | [optional] 
**Type** | [**HTTPTokenAuthType**](HTTPTokenAuthType.md) |  | 
**UrlParameters** | Pointer to [**[]UrlParamUpdate**](UrlParamUpdate.md) | The &#x60;HTTPTokenAuthUpdate&#x60; &#x60;url_parameters&#x60;. | [optional] 

## Methods

### NewHTTPTokenAuthUpdate

`func NewHTTPTokenAuthUpdate(type_ HTTPTokenAuthType, ) *HTTPTokenAuthUpdate`

NewHTTPTokenAuthUpdate instantiates a new HTTPTokenAuthUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHTTPTokenAuthUpdateWithDefaults

`func NewHTTPTokenAuthUpdateWithDefaults() *HTTPTokenAuthUpdate`

NewHTTPTokenAuthUpdateWithDefaults instantiates a new HTTPTokenAuthUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBody

`func (o *HTTPTokenAuthUpdate) GetBody() HTTPBody`

GetBody returns the Body field if non-nil, zero value otherwise.

### GetBodyOk

`func (o *HTTPTokenAuthUpdate) GetBodyOk() (*HTTPBody, bool)`

GetBodyOk returns a tuple with the Body field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBody

`func (o *HTTPTokenAuthUpdate) SetBody(v HTTPBody)`

SetBody sets Body field to given value.

### HasBody

`func (o *HTTPTokenAuthUpdate) HasBody() bool`

HasBody returns a boolean if a field has been set.

### GetHeaders

`func (o *HTTPTokenAuthUpdate) GetHeaders() []HTTPHeaderUpdate`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *HTTPTokenAuthUpdate) GetHeadersOk() (*[]HTTPHeaderUpdate, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *HTTPTokenAuthUpdate) SetHeaders(v []HTTPHeaderUpdate)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *HTTPTokenAuthUpdate) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.

### GetTokens

`func (o *HTTPTokenAuthUpdate) GetTokens() []HTTPTokenUpdate`

GetTokens returns the Tokens field if non-nil, zero value otherwise.

### GetTokensOk

`func (o *HTTPTokenAuthUpdate) GetTokensOk() (*[]HTTPTokenUpdate, bool)`

GetTokensOk returns a tuple with the Tokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokens

`func (o *HTTPTokenAuthUpdate) SetTokens(v []HTTPTokenUpdate)`

SetTokens sets Tokens field to given value.

### HasTokens

`func (o *HTTPTokenAuthUpdate) HasTokens() bool`

HasTokens returns a boolean if a field has been set.

### GetType

`func (o *HTTPTokenAuthUpdate) GetType() HTTPTokenAuthType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HTTPTokenAuthUpdate) GetTypeOk() (*HTTPTokenAuthType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HTTPTokenAuthUpdate) SetType(v HTTPTokenAuthType)`

SetType sets Type field to given value.


### GetUrlParameters

`func (o *HTTPTokenAuthUpdate) GetUrlParameters() []UrlParamUpdate`

GetUrlParameters returns the UrlParameters field if non-nil, zero value otherwise.

### GetUrlParametersOk

`func (o *HTTPTokenAuthUpdate) GetUrlParametersOk() (*[]UrlParamUpdate, bool)`

GetUrlParametersOk returns a tuple with the UrlParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlParameters

`func (o *HTTPTokenAuthUpdate) SetUrlParameters(v []UrlParamUpdate)`

SetUrlParameters sets UrlParameters field to given value.

### HasUrlParameters

`func (o *HTTPTokenAuthUpdate) HasUrlParameters() bool`

HasUrlParameters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


