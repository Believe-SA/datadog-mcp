# ObservabilityPipelineHttpServerSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthStrategy** | [**ObservabilityPipelineHttpServerSourceAuthStrategy**](ObservabilityPipelineHttpServerSourceAuthStrategy.md) |  | 
**Decoding** | [**ObservabilityPipelineDecoding**](ObservabilityPipelineDecoding.md) |  | 
**Id** | **string** | Unique ID for the HTTP server source. | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineHttpServerSourceType**](ObservabilityPipelineHttpServerSourceType.md) |  | [default to HTTP_SERVER]

## Methods

### NewObservabilityPipelineHttpServerSource

`func NewObservabilityPipelineHttpServerSource(authStrategy ObservabilityPipelineHttpServerSourceAuthStrategy, decoding ObservabilityPipelineDecoding, id string, type_ ObservabilityPipelineHttpServerSourceType, ) *ObservabilityPipelineHttpServerSource`

NewObservabilityPipelineHttpServerSource instantiates a new ObservabilityPipelineHttpServerSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineHttpServerSourceWithDefaults

`func NewObservabilityPipelineHttpServerSourceWithDefaults() *ObservabilityPipelineHttpServerSource`

NewObservabilityPipelineHttpServerSourceWithDefaults instantiates a new ObservabilityPipelineHttpServerSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthStrategy

`func (o *ObservabilityPipelineHttpServerSource) GetAuthStrategy() ObservabilityPipelineHttpServerSourceAuthStrategy`

GetAuthStrategy returns the AuthStrategy field if non-nil, zero value otherwise.

### GetAuthStrategyOk

`func (o *ObservabilityPipelineHttpServerSource) GetAuthStrategyOk() (*ObservabilityPipelineHttpServerSourceAuthStrategy, bool)`

GetAuthStrategyOk returns a tuple with the AuthStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthStrategy

`func (o *ObservabilityPipelineHttpServerSource) SetAuthStrategy(v ObservabilityPipelineHttpServerSourceAuthStrategy)`

SetAuthStrategy sets AuthStrategy field to given value.


### GetDecoding

`func (o *ObservabilityPipelineHttpServerSource) GetDecoding() ObservabilityPipelineDecoding`

GetDecoding returns the Decoding field if non-nil, zero value otherwise.

### GetDecodingOk

`func (o *ObservabilityPipelineHttpServerSource) GetDecodingOk() (*ObservabilityPipelineDecoding, bool)`

GetDecodingOk returns a tuple with the Decoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecoding

`func (o *ObservabilityPipelineHttpServerSource) SetDecoding(v ObservabilityPipelineDecoding)`

SetDecoding sets Decoding field to given value.


### GetId

`func (o *ObservabilityPipelineHttpServerSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineHttpServerSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineHttpServerSource) SetId(v string)`

SetId sets Id field to given value.


### GetTls

`func (o *ObservabilityPipelineHttpServerSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineHttpServerSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineHttpServerSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineHttpServerSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineHttpServerSource) GetType() ObservabilityPipelineHttpServerSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineHttpServerSource) GetTypeOk() (*ObservabilityPipelineHttpServerSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineHttpServerSource) SetType(v ObservabilityPipelineHttpServerSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


