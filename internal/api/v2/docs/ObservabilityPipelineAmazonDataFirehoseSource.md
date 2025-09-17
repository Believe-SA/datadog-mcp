# ObservabilityPipelineAmazonDataFirehoseSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | Pointer to [**ObservabilityPipelineAwsAuth**](ObservabilityPipelineAwsAuth.md) |  | [optional] 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineAmazonDataFirehoseSourceType**](ObservabilityPipelineAmazonDataFirehoseSourceType.md) |  | [default to AMAZON_DATA_FIREHOSE]

## Methods

### NewObservabilityPipelineAmazonDataFirehoseSource

`func NewObservabilityPipelineAmazonDataFirehoseSource(id string, type_ ObservabilityPipelineAmazonDataFirehoseSourceType, ) *ObservabilityPipelineAmazonDataFirehoseSource`

NewObservabilityPipelineAmazonDataFirehoseSource instantiates a new ObservabilityPipelineAmazonDataFirehoseSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineAmazonDataFirehoseSourceWithDefaults

`func NewObservabilityPipelineAmazonDataFirehoseSourceWithDefaults() *ObservabilityPipelineAmazonDataFirehoseSource`

NewObservabilityPipelineAmazonDataFirehoseSourceWithDefaults instantiates a new ObservabilityPipelineAmazonDataFirehoseSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) GetAuth() ObservabilityPipelineAwsAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) GetAuthOk() (*ObservabilityPipelineAwsAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) SetAuth(v ObservabilityPipelineAwsAuth)`

SetAuth sets Auth field to given value.

### HasAuth

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) HasAuth() bool`

HasAuth returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) SetId(v string)`

SetId sets Id field to given value.


### GetTls

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) GetType() ObservabilityPipelineAmazonDataFirehoseSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) GetTypeOk() (*ObservabilityPipelineAmazonDataFirehoseSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineAmazonDataFirehoseSource) SetType(v ObservabilityPipelineAmazonDataFirehoseSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


