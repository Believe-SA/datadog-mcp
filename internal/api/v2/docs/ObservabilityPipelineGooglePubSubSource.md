# ObservabilityPipelineGooglePubSubSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | [**ObservabilityPipelineGcpAuth**](ObservabilityPipelineGcpAuth.md) |  | 
**Decoding** | [**ObservabilityPipelineDecoding**](ObservabilityPipelineDecoding.md) |  | 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Project** | **string** | The GCP project ID that owns the Pub/Sub subscription. | 
**Subscription** | **string** | The Pub/Sub subscription name from which messages are consumed. | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineGooglePubSubSourceType**](ObservabilityPipelineGooglePubSubSourceType.md) |  | [default to GOOGLE_PUBSUB]

## Methods

### NewObservabilityPipelineGooglePubSubSource

`func NewObservabilityPipelineGooglePubSubSource(auth ObservabilityPipelineGcpAuth, decoding ObservabilityPipelineDecoding, id string, project string, subscription string, type_ ObservabilityPipelineGooglePubSubSourceType, ) *ObservabilityPipelineGooglePubSubSource`

NewObservabilityPipelineGooglePubSubSource instantiates a new ObservabilityPipelineGooglePubSubSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineGooglePubSubSourceWithDefaults

`func NewObservabilityPipelineGooglePubSubSourceWithDefaults() *ObservabilityPipelineGooglePubSubSource`

NewObservabilityPipelineGooglePubSubSourceWithDefaults instantiates a new ObservabilityPipelineGooglePubSubSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *ObservabilityPipelineGooglePubSubSource) GetAuth() ObservabilityPipelineGcpAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ObservabilityPipelineGooglePubSubSource) GetAuthOk() (*ObservabilityPipelineGcpAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ObservabilityPipelineGooglePubSubSource) SetAuth(v ObservabilityPipelineGcpAuth)`

SetAuth sets Auth field to given value.


### GetDecoding

`func (o *ObservabilityPipelineGooglePubSubSource) GetDecoding() ObservabilityPipelineDecoding`

GetDecoding returns the Decoding field if non-nil, zero value otherwise.

### GetDecodingOk

`func (o *ObservabilityPipelineGooglePubSubSource) GetDecodingOk() (*ObservabilityPipelineDecoding, bool)`

GetDecodingOk returns a tuple with the Decoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecoding

`func (o *ObservabilityPipelineGooglePubSubSource) SetDecoding(v ObservabilityPipelineDecoding)`

SetDecoding sets Decoding field to given value.


### GetId

`func (o *ObservabilityPipelineGooglePubSubSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineGooglePubSubSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineGooglePubSubSource) SetId(v string)`

SetId sets Id field to given value.


### GetProject

`func (o *ObservabilityPipelineGooglePubSubSource) GetProject() string`

GetProject returns the Project field if non-nil, zero value otherwise.

### GetProjectOk

`func (o *ObservabilityPipelineGooglePubSubSource) GetProjectOk() (*string, bool)`

GetProjectOk returns a tuple with the Project field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProject

`func (o *ObservabilityPipelineGooglePubSubSource) SetProject(v string)`

SetProject sets Project field to given value.


### GetSubscription

`func (o *ObservabilityPipelineGooglePubSubSource) GetSubscription() string`

GetSubscription returns the Subscription field if non-nil, zero value otherwise.

### GetSubscriptionOk

`func (o *ObservabilityPipelineGooglePubSubSource) GetSubscriptionOk() (*string, bool)`

GetSubscriptionOk returns a tuple with the Subscription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscription

`func (o *ObservabilityPipelineGooglePubSubSource) SetSubscription(v string)`

SetSubscription sets Subscription field to given value.


### GetTls

`func (o *ObservabilityPipelineGooglePubSubSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineGooglePubSubSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineGooglePubSubSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineGooglePubSubSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineGooglePubSubSource) GetType() ObservabilityPipelineGooglePubSubSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineGooglePubSubSource) GetTypeOk() (*ObservabilityPipelineGooglePubSubSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineGooglePubSubSource) SetType(v ObservabilityPipelineGooglePubSubSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


