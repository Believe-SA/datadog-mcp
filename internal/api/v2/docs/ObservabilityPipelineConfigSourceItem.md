# ObservabilityPipelineConfigSourceItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupId** | **string** | Consumer group ID used by the Kafka client. | 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**LibrdkafkaOptions** | Pointer to [**[]ObservabilityPipelineKafkaSourceLibrdkafkaOption**](ObservabilityPipelineKafkaSourceLibrdkafkaOption.md) | Optional list of advanced Kafka client configuration options, defined as key-value pairs. | [optional] 
**Sasl** | Pointer to [**ObservabilityPipelineKafkaSourceSasl**](ObservabilityPipelineKafkaSourceSasl.md) |  | [optional] 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Topics** | **[]string** | A list of Kafka topic names to subscribe to. The source ingests messages from each topic specified. | 
**Type** | [**ObservabilityPipelineSocketSourceType**](ObservabilityPipelineSocketSourceType.md) |  | [default to SOCKET]
**Auth** | [**ObservabilityPipelineGcpAuth**](ObservabilityPipelineGcpAuth.md) |  | 
**Region** | **string** | AWS region where the S3 bucket resides. | 
**AuthStrategy** | [**ObservabilityPipelineHttpClientSourceAuthStrategy**](ObservabilityPipelineHttpClientSourceAuthStrategy.md) |  | 
**Decoding** | [**ObservabilityPipelineDecoding**](ObservabilityPipelineDecoding.md) |  | 
**Mode** | [**ObservabilityPipelineSocketSourceMode**](ObservabilityPipelineSocketSourceMode.md) |  | 
**Project** | **string** | The GCP project ID that owns the Pub/Sub subscription. | 
**Subscription** | **string** | The Pub/Sub subscription name from which messages are consumed. | 
**ScrapeIntervalSecs** | Pointer to **int64** | The interval (in seconds) between HTTP scrape requests. | [optional] 
**ScrapeTimeoutSecs** | Pointer to **int64** | The timeout (in seconds) for each scrape request. | [optional] 
**Framing** | [**ObservabilityPipelineSocketSourceFraming**](ObservabilityPipelineSocketSourceFraming.md) |  | 

## Methods

### NewObservabilityPipelineConfigSourceItem

`func NewObservabilityPipelineConfigSourceItem(groupId string, id string, topics []string, type_ ObservabilityPipelineSocketSourceType, auth ObservabilityPipelineGcpAuth, region string, authStrategy ObservabilityPipelineHttpClientSourceAuthStrategy, decoding ObservabilityPipelineDecoding, mode ObservabilityPipelineSocketSourceMode, project string, subscription string, framing ObservabilityPipelineSocketSourceFraming, ) *ObservabilityPipelineConfigSourceItem`

NewObservabilityPipelineConfigSourceItem instantiates a new ObservabilityPipelineConfigSourceItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineConfigSourceItemWithDefaults

`func NewObservabilityPipelineConfigSourceItemWithDefaults() *ObservabilityPipelineConfigSourceItem`

NewObservabilityPipelineConfigSourceItemWithDefaults instantiates a new ObservabilityPipelineConfigSourceItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupId

`func (o *ObservabilityPipelineConfigSourceItem) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *ObservabilityPipelineConfigSourceItem) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *ObservabilityPipelineConfigSourceItem) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.


### GetId

`func (o *ObservabilityPipelineConfigSourceItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineConfigSourceItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineConfigSourceItem) SetId(v string)`

SetId sets Id field to given value.


### GetLibrdkafkaOptions

`func (o *ObservabilityPipelineConfigSourceItem) GetLibrdkafkaOptions() []ObservabilityPipelineKafkaSourceLibrdkafkaOption`

GetLibrdkafkaOptions returns the LibrdkafkaOptions field if non-nil, zero value otherwise.

### GetLibrdkafkaOptionsOk

`func (o *ObservabilityPipelineConfigSourceItem) GetLibrdkafkaOptionsOk() (*[]ObservabilityPipelineKafkaSourceLibrdkafkaOption, bool)`

GetLibrdkafkaOptionsOk returns a tuple with the LibrdkafkaOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrdkafkaOptions

`func (o *ObservabilityPipelineConfigSourceItem) SetLibrdkafkaOptions(v []ObservabilityPipelineKafkaSourceLibrdkafkaOption)`

SetLibrdkafkaOptions sets LibrdkafkaOptions field to given value.

### HasLibrdkafkaOptions

`func (o *ObservabilityPipelineConfigSourceItem) HasLibrdkafkaOptions() bool`

HasLibrdkafkaOptions returns a boolean if a field has been set.

### GetSasl

`func (o *ObservabilityPipelineConfigSourceItem) GetSasl() ObservabilityPipelineKafkaSourceSasl`

GetSasl returns the Sasl field if non-nil, zero value otherwise.

### GetSaslOk

`func (o *ObservabilityPipelineConfigSourceItem) GetSaslOk() (*ObservabilityPipelineKafkaSourceSasl, bool)`

GetSaslOk returns a tuple with the Sasl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSasl

`func (o *ObservabilityPipelineConfigSourceItem) SetSasl(v ObservabilityPipelineKafkaSourceSasl)`

SetSasl sets Sasl field to given value.

### HasSasl

`func (o *ObservabilityPipelineConfigSourceItem) HasSasl() bool`

HasSasl returns a boolean if a field has been set.

### GetTls

`func (o *ObservabilityPipelineConfigSourceItem) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineConfigSourceItem) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineConfigSourceItem) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineConfigSourceItem) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetTopics

`func (o *ObservabilityPipelineConfigSourceItem) GetTopics() []string`

GetTopics returns the Topics field if non-nil, zero value otherwise.

### GetTopicsOk

`func (o *ObservabilityPipelineConfigSourceItem) GetTopicsOk() (*[]string, bool)`

GetTopicsOk returns a tuple with the Topics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopics

`func (o *ObservabilityPipelineConfigSourceItem) SetTopics(v []string)`

SetTopics sets Topics field to given value.


### GetType

`func (o *ObservabilityPipelineConfigSourceItem) GetType() ObservabilityPipelineSocketSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineConfigSourceItem) GetTypeOk() (*ObservabilityPipelineSocketSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineConfigSourceItem) SetType(v ObservabilityPipelineSocketSourceType)`

SetType sets Type field to given value.


### GetAuth

`func (o *ObservabilityPipelineConfigSourceItem) GetAuth() ObservabilityPipelineGcpAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ObservabilityPipelineConfigSourceItem) GetAuthOk() (*ObservabilityPipelineGcpAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ObservabilityPipelineConfigSourceItem) SetAuth(v ObservabilityPipelineGcpAuth)`

SetAuth sets Auth field to given value.


### GetRegion

`func (o *ObservabilityPipelineConfigSourceItem) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ObservabilityPipelineConfigSourceItem) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ObservabilityPipelineConfigSourceItem) SetRegion(v string)`

SetRegion sets Region field to given value.


### GetAuthStrategy

`func (o *ObservabilityPipelineConfigSourceItem) GetAuthStrategy() ObservabilityPipelineHttpClientSourceAuthStrategy`

GetAuthStrategy returns the AuthStrategy field if non-nil, zero value otherwise.

### GetAuthStrategyOk

`func (o *ObservabilityPipelineConfigSourceItem) GetAuthStrategyOk() (*ObservabilityPipelineHttpClientSourceAuthStrategy, bool)`

GetAuthStrategyOk returns a tuple with the AuthStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthStrategy

`func (o *ObservabilityPipelineConfigSourceItem) SetAuthStrategy(v ObservabilityPipelineHttpClientSourceAuthStrategy)`

SetAuthStrategy sets AuthStrategy field to given value.


### GetDecoding

`func (o *ObservabilityPipelineConfigSourceItem) GetDecoding() ObservabilityPipelineDecoding`

GetDecoding returns the Decoding field if non-nil, zero value otherwise.

### GetDecodingOk

`func (o *ObservabilityPipelineConfigSourceItem) GetDecodingOk() (*ObservabilityPipelineDecoding, bool)`

GetDecodingOk returns a tuple with the Decoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecoding

`func (o *ObservabilityPipelineConfigSourceItem) SetDecoding(v ObservabilityPipelineDecoding)`

SetDecoding sets Decoding field to given value.


### GetMode

`func (o *ObservabilityPipelineConfigSourceItem) GetMode() ObservabilityPipelineSocketSourceMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ObservabilityPipelineConfigSourceItem) GetModeOk() (*ObservabilityPipelineSocketSourceMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ObservabilityPipelineConfigSourceItem) SetMode(v ObservabilityPipelineSocketSourceMode)`

SetMode sets Mode field to given value.


### GetProject

`func (o *ObservabilityPipelineConfigSourceItem) GetProject() string`

GetProject returns the Project field if non-nil, zero value otherwise.

### GetProjectOk

`func (o *ObservabilityPipelineConfigSourceItem) GetProjectOk() (*string, bool)`

GetProjectOk returns a tuple with the Project field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProject

`func (o *ObservabilityPipelineConfigSourceItem) SetProject(v string)`

SetProject sets Project field to given value.


### GetSubscription

`func (o *ObservabilityPipelineConfigSourceItem) GetSubscription() string`

GetSubscription returns the Subscription field if non-nil, zero value otherwise.

### GetSubscriptionOk

`func (o *ObservabilityPipelineConfigSourceItem) GetSubscriptionOk() (*string, bool)`

GetSubscriptionOk returns a tuple with the Subscription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscription

`func (o *ObservabilityPipelineConfigSourceItem) SetSubscription(v string)`

SetSubscription sets Subscription field to given value.


### GetScrapeIntervalSecs

`func (o *ObservabilityPipelineConfigSourceItem) GetScrapeIntervalSecs() int64`

GetScrapeIntervalSecs returns the ScrapeIntervalSecs field if non-nil, zero value otherwise.

### GetScrapeIntervalSecsOk

`func (o *ObservabilityPipelineConfigSourceItem) GetScrapeIntervalSecsOk() (*int64, bool)`

GetScrapeIntervalSecsOk returns a tuple with the ScrapeIntervalSecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrapeIntervalSecs

`func (o *ObservabilityPipelineConfigSourceItem) SetScrapeIntervalSecs(v int64)`

SetScrapeIntervalSecs sets ScrapeIntervalSecs field to given value.

### HasScrapeIntervalSecs

`func (o *ObservabilityPipelineConfigSourceItem) HasScrapeIntervalSecs() bool`

HasScrapeIntervalSecs returns a boolean if a field has been set.

### GetScrapeTimeoutSecs

`func (o *ObservabilityPipelineConfigSourceItem) GetScrapeTimeoutSecs() int64`

GetScrapeTimeoutSecs returns the ScrapeTimeoutSecs field if non-nil, zero value otherwise.

### GetScrapeTimeoutSecsOk

`func (o *ObservabilityPipelineConfigSourceItem) GetScrapeTimeoutSecsOk() (*int64, bool)`

GetScrapeTimeoutSecsOk returns a tuple with the ScrapeTimeoutSecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScrapeTimeoutSecs

`func (o *ObservabilityPipelineConfigSourceItem) SetScrapeTimeoutSecs(v int64)`

SetScrapeTimeoutSecs sets ScrapeTimeoutSecs field to given value.

### HasScrapeTimeoutSecs

`func (o *ObservabilityPipelineConfigSourceItem) HasScrapeTimeoutSecs() bool`

HasScrapeTimeoutSecs returns a boolean if a field has been set.

### GetFraming

`func (o *ObservabilityPipelineConfigSourceItem) GetFraming() ObservabilityPipelineSocketSourceFraming`

GetFraming returns the Framing field if non-nil, zero value otherwise.

### GetFramingOk

`func (o *ObservabilityPipelineConfigSourceItem) GetFramingOk() (*ObservabilityPipelineSocketSourceFraming, bool)`

GetFramingOk returns a tuple with the Framing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFraming

`func (o *ObservabilityPipelineConfigSourceItem) SetFraming(v ObservabilityPipelineSocketSourceFraming)`

SetFraming sets Framing field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


