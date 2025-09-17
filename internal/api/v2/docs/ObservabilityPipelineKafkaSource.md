# ObservabilityPipelineKafkaSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupId** | **string** | Consumer group ID used by the Kafka client. | 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**LibrdkafkaOptions** | Pointer to [**[]ObservabilityPipelineKafkaSourceLibrdkafkaOption**](ObservabilityPipelineKafkaSourceLibrdkafkaOption.md) | Optional list of advanced Kafka client configuration options, defined as key-value pairs. | [optional] 
**Sasl** | Pointer to [**ObservabilityPipelineKafkaSourceSasl**](ObservabilityPipelineKafkaSourceSasl.md) |  | [optional] 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Topics** | **[]string** | A list of Kafka topic names to subscribe to. The source ingests messages from each topic specified. | 
**Type** | [**ObservabilityPipelineKafkaSourceType**](ObservabilityPipelineKafkaSourceType.md) |  | [default to KAFKA]

## Methods

### NewObservabilityPipelineKafkaSource

`func NewObservabilityPipelineKafkaSource(groupId string, id string, topics []string, type_ ObservabilityPipelineKafkaSourceType, ) *ObservabilityPipelineKafkaSource`

NewObservabilityPipelineKafkaSource instantiates a new ObservabilityPipelineKafkaSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineKafkaSourceWithDefaults

`func NewObservabilityPipelineKafkaSourceWithDefaults() *ObservabilityPipelineKafkaSource`

NewObservabilityPipelineKafkaSourceWithDefaults instantiates a new ObservabilityPipelineKafkaSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupId

`func (o *ObservabilityPipelineKafkaSource) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *ObservabilityPipelineKafkaSource) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *ObservabilityPipelineKafkaSource) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.


### GetId

`func (o *ObservabilityPipelineKafkaSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineKafkaSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineKafkaSource) SetId(v string)`

SetId sets Id field to given value.


### GetLibrdkafkaOptions

`func (o *ObservabilityPipelineKafkaSource) GetLibrdkafkaOptions() []ObservabilityPipelineKafkaSourceLibrdkafkaOption`

GetLibrdkafkaOptions returns the LibrdkafkaOptions field if non-nil, zero value otherwise.

### GetLibrdkafkaOptionsOk

`func (o *ObservabilityPipelineKafkaSource) GetLibrdkafkaOptionsOk() (*[]ObservabilityPipelineKafkaSourceLibrdkafkaOption, bool)`

GetLibrdkafkaOptionsOk returns a tuple with the LibrdkafkaOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibrdkafkaOptions

`func (o *ObservabilityPipelineKafkaSource) SetLibrdkafkaOptions(v []ObservabilityPipelineKafkaSourceLibrdkafkaOption)`

SetLibrdkafkaOptions sets LibrdkafkaOptions field to given value.

### HasLibrdkafkaOptions

`func (o *ObservabilityPipelineKafkaSource) HasLibrdkafkaOptions() bool`

HasLibrdkafkaOptions returns a boolean if a field has been set.

### GetSasl

`func (o *ObservabilityPipelineKafkaSource) GetSasl() ObservabilityPipelineKafkaSourceSasl`

GetSasl returns the Sasl field if non-nil, zero value otherwise.

### GetSaslOk

`func (o *ObservabilityPipelineKafkaSource) GetSaslOk() (*ObservabilityPipelineKafkaSourceSasl, bool)`

GetSaslOk returns a tuple with the Sasl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSasl

`func (o *ObservabilityPipelineKafkaSource) SetSasl(v ObservabilityPipelineKafkaSourceSasl)`

SetSasl sets Sasl field to given value.

### HasSasl

`func (o *ObservabilityPipelineKafkaSource) HasSasl() bool`

HasSasl returns a boolean if a field has been set.

### GetTls

`func (o *ObservabilityPipelineKafkaSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineKafkaSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineKafkaSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineKafkaSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetTopics

`func (o *ObservabilityPipelineKafkaSource) GetTopics() []string`

GetTopics returns the Topics field if non-nil, zero value otherwise.

### GetTopicsOk

`func (o *ObservabilityPipelineKafkaSource) GetTopicsOk() (*[]string, bool)`

GetTopicsOk returns a tuple with the Topics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopics

`func (o *ObservabilityPipelineKafkaSource) SetTopics(v []string)`

SetTopics sets Topics field to given value.


### GetType

`func (o *ObservabilityPipelineKafkaSource) GetType() ObservabilityPipelineKafkaSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineKafkaSource) GetTypeOk() (*ObservabilityPipelineKafkaSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineKafkaSource) SetType(v ObservabilityPipelineKafkaSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


