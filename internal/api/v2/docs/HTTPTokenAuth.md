# HTTPTokenAuth

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Body** | Pointer to [**HTTPBody**](HTTPBody.md) |  | [optional] 
**Headers** | Pointer to [**[]HTTPHeader**](HTTPHeader.md) | The &#x60;HTTPTokenAuth&#x60; &#x60;headers&#x60;. | [optional] 
**Tokens** | Pointer to [**[]HTTPToken**](HTTPToken.md) | The &#x60;HTTPTokenAuth&#x60; &#x60;tokens&#x60;. | [optional] 
**Type** | [**HTTPTokenAuthType**](HTTPTokenAuthType.md) |  | 
**UrlParameters** | Pointer to [**[]UrlParam**](UrlParam.md) | The &#x60;HTTPTokenAuth&#x60; &#x60;url_parameters&#x60;. | [optional] 

## Methods

### NewHTTPTokenAuth

`func NewHTTPTokenAuth(type_ HTTPTokenAuthType, ) *HTTPTokenAuth`

NewHTTPTokenAuth instantiates a new HTTPTokenAuth object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHTTPTokenAuthWithDefaults

`func NewHTTPTokenAuthWithDefaults() *HTTPTokenAuth`

NewHTTPTokenAuthWithDefaults instantiates a new HTTPTokenAuth object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBody

`func (o *HTTPTokenAuth) GetBody() HTTPBody`

GetBody returns the Body field if non-nil, zero value otherwise.

### GetBodyOk

`func (o *HTTPTokenAuth) GetBodyOk() (*HTTPBody, bool)`

GetBodyOk returns a tuple with the Body field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBody

`func (o *HTTPTokenAuth) SetBody(v HTTPBody)`

SetBody sets Body field to given value.

### HasBody

`func (o *HTTPTokenAuth) HasBody() bool`

HasBody returns a boolean if a field has been set.

### GetHeaders

`func (o *HTTPTokenAuth) GetHeaders() []HTTPHeader`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *HTTPTokenAuth) GetHeadersOk() (*[]HTTPHeader, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *HTTPTokenAuth) SetHeaders(v []HTTPHeader)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *HTTPTokenAuth) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.

### GetTokens

`func (o *HTTPTokenAuth) GetTokens() []HTTPToken`

GetTokens returns the Tokens field if non-nil, zero value otherwise.

### GetTokensOk

`func (o *HTTPTokenAuth) GetTokensOk() (*[]HTTPToken, bool)`

GetTokensOk returns a tuple with the Tokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokens

`func (o *HTTPTokenAuth) SetTokens(v []HTTPToken)`

SetTokens sets Tokens field to given value.

### HasTokens

`func (o *HTTPTokenAuth) HasTokens() bool`

HasTokens returns a boolean if a field has been set.

### GetType

`func (o *HTTPTokenAuth) GetType() HTTPTokenAuthType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HTTPTokenAuth) GetTypeOk() (*HTTPTokenAuthType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HTTPTokenAuth) SetType(v HTTPTokenAuthType)`

SetType sets Type field to given value.


### GetUrlParameters

`func (o *HTTPTokenAuth) GetUrlParameters() []UrlParam`

GetUrlParameters returns the UrlParameters field if non-nil, zero value otherwise.

### GetUrlParametersOk

`func (o *HTTPTokenAuth) GetUrlParametersOk() (*[]UrlParam, bool)`

GetUrlParametersOk returns a tuple with the UrlParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlParameters

`func (o *HTTPTokenAuth) SetUrlParameters(v []UrlParam)`

SetUrlParameters sets UrlParameters field to given value.

### HasUrlParameters

`func (o *HTTPTokenAuth) HasUrlParameters() bool`

HasUrlParameters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


