# ObservabilityPipelineHttpClientSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthStrategy** | Pointer to [**ObservabilityPipelineHttpClientSourceAuthStrategy**](ObservabilityPipelineHttpClientSourceAuthStrategy.md) |  | [optional] 
**Decoding** | [**ObservabilityPipelineDecoding**](ObservabilityPipelineDecoding.md) |  | 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**ScrapeIntervalSecs** | Pointer to **int64** | The interval (in seconds) between HTTP scrape requests. | [optional] 
**ScrapeTimeoutSecs** | Pointer to **int64** | The timeout (in seconds) for each scrape request. | [optional] 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineHttpClientSourceType**](ObservabilityPipelineHttpClientSourceType.md) |  | [default to HTTP_CLIENT]

## Methods

### NewObservabilityPipelineHttpClientSource

`func NewObservabilityPipelineHttpClientSource(decoding ObservabilityPipelineDecoding, id string, type_ ObservabilityPipelineHttpClientSourceType, ) *ObservabilityPipelineHttpClientSource`

NewObservabilityPipelineHttpClientSource instantiates a new ObservabilityPipelineHttpClientSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineHttpClientSourceWithDefaults

`func NewObservabilityPipelineHttpClientSourceWithDefaults() *ObservabilityPipelineHttpClientSource`

NewObservabilityPipelineHttpClientSourceWithDefaults instantiates a new ObservabilityPipelineHttpClientSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthStrategy

`func (o *ObservabilityPipelineHttpClientSource) GetAuthStrategy() ObservabilityPipelineHttpClientSourceAuthStrategy`

GetAuthStrategy returns the AuthStrategy field if non-nil, zero value otherwise.

### GetAuthStrategyOk

`func (o *ObservabilityPipelineHttpClientSource) GetAuthStrategyOk() (*ObservabilityPipelineHttpClientSourceAuthStrategy, bool)`

GetAuthStrategyOk returns a tuple with the AuthStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthStrategy

`func (o *ObservabilityPipelineHttpClientSource) SetAuthStrategy(v ObservabilityPipelineHttpClientSourceAuthStrategy)`

SetAuthStrategy sets AuthStrategy field to given value.

### HasAuthStrategy

`func (o *ObservabilityPipelineHttpClientSource) HasAuthStrategy() bool`

HasAuthStrategy returns a boolean if a field has been set.

### GetDecoding

`func (o *ObservabilityPipelineHttpClientSource) GetDecoding() ObservabilityPipelineDecoding`

GetDecoding returns the Decoding field if non-nil, zero value otherwise.

### GetDecodingOk

`func (o *ObservabilityPipelineHttpClientSource) GetDecodingOk() (*ObservabilityPipelineDecoding, bool)`

GetDecodingOk returns a tuple with the Decoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecoding

`func (o *ObservabilityPipelineHttpClientSource) SetDecoding(v ObservabilityPipelineDecoding)`

SetDecoding sets Decoding field to given value.


### GetId

`func (o *ObservabilityPipelineHttpClientSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineHttpClientSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineHttpClientSource) SetId(v string)`

SetId sets Id field to given value.


### GetScrapeIntervalSecs

`func (o *ObservabilityPipelineHttpClientSource) GetScrapeIntervalSecs() int64`

GetScrapeIntervalSecs returns the ScrapeIntervalSecs field if non-nil, zero value otherwise.

### GetScrapeIntervalSecsOk

`func (o *ObservabilityPipelineHttpClientSource) GetScrapeIntervalSecsOk() (*int64, bool)`

GetScrapeIntervalSecsOk returns a tuple with the ScrapeIntervalSecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrapeIntervalSecs

`func (o *ObservabilityPipelineHttpClientSource) SetScrapeIntervalSecs(v int64)`

SetScrapeIntervalSecs sets ScrapeIntervalSecs field to given value.

### HasScrapeIntervalSecs

`func (o *ObservabilityPipelineHttpClientSource) HasScrapeIntervalSecs() bool`

HasScrapeIntervalSecs returns a boolean if a field has been set.

### GetScrapeTimeoutSecs

`func (o *ObservabilityPipelineHttpClientSource) GetScrapeTimeoutSecs() int64`

GetScrapeTimeoutSecs returns the ScrapeTimeoutSecs field if non-nil, zero value otherwise.

### GetScrapeTimeoutSecsOk

`func (o *ObservabilityPipelineHttpClientSource) GetScrapeTimeoutSecsOk() (*int64, bool)`

GetScrapeTimeoutSecsOk returns a tuple with the ScrapeTimeoutSecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrapeTimeoutSecs

`func (o *ObservabilityPipelineHttpClientSource) SetScrapeTimeoutSecs(v int64)`

SetScrapeTimeoutSecs sets ScrapeTimeoutSecs field to given value.

### HasScrapeTimeoutSecs

`func (o *ObservabilityPipelineHttpClientSource) HasScrapeTimeoutSecs() bool`

HasScrapeTimeoutSecs returns a boolean if a field has been set.

### GetTls

`func (o *ObservabilityPipelineHttpClientSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineHttpClientSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineHttpClientSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineHttpClientSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineHttpClientSource) GetType() ObservabilityPipelineHttpClientSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineHttpClientSource) GetTypeOk() (*ObservabilityPipelineHttpClientSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineHttpClientSource) SetType(v ObservabilityPipelineHttpClientSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


