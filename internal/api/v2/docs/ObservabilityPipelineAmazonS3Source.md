# ObservabilityPipelineAmazonS3Source

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | Pointer to [**ObservabilityPipelineAwsAuth**](ObservabilityPipelineAwsAuth.md) |  | [optional] 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Region** | **string** | AWS region where the S3 bucket resides. | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineAmazonS3SourceType**](ObservabilityPipelineAmazonS3SourceType.md) |  | [default to AMAZON_S3]

## Methods

### NewObservabilityPipelineAmazonS3Source

`func NewObservabilityPipelineAmazonS3Source(id string, region string, type_ ObservabilityPipelineAmazonS3SourceType, ) *ObservabilityPipelineAmazonS3Source`

NewObservabilityPipelineAmazonS3Source instantiates a new ObservabilityPipelineAmazonS3Source object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineAmazonS3SourceWithDefaults

`func NewObservabilityPipelineAmazonS3SourceWithDefaults() *ObservabilityPipelineAmazonS3Source`

NewObservabilityPipelineAmazonS3SourceWithDefaults instantiates a new ObservabilityPipelineAmazonS3Source object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *ObservabilityPipelineAmazonS3Source) GetAuth() ObservabilityPipelineAwsAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ObservabilityPipelineAmazonS3Source) GetAuthOk() (*ObservabilityPipelineAwsAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ObservabilityPipelineAmazonS3Source) SetAuth(v ObservabilityPipelineAwsAuth)`

SetAuth sets Auth field to given value.

### HasAuth

`func (o *ObservabilityPipelineAmazonS3Source) HasAuth() bool`

HasAuth returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineAmazonS3Source) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineAmazonS3Source) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineAmazonS3Source) SetId(v string)`

SetId sets Id field to given value.


### GetRegion

`func (o *ObservabilityPipelineAmazonS3Source) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ObservabilityPipelineAmazonS3Source) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ObservabilityPipelineAmazonS3Source) SetRegion(v string)`

SetRegion sets Region field to given value.


### GetTls

`func (o *ObservabilityPipelineAmazonS3Source) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineAmazonS3Source) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineAmazonS3Source) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineAmazonS3Source) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineAmazonS3Source) GetType() ObservabilityPipelineAmazonS3SourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineAmazonS3Source) GetTypeOk() (*ObservabilityPipelineAmazonS3SourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineAmazonS3Source) SetType(v ObservabilityPipelineAmazonS3SourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


