# ObservabilityPipelineAmazonS3Destination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | Pointer to [**ObservabilityPipelineAwsAuth**](ObservabilityPipelineAwsAuth.md) |  | [optional] 
**Bucket** | **string** | S3 bucket name. | 
**Id** | **string** | Unique identifier for the destination component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**KeyPrefix** | Pointer to **string** | Optional prefix for object keys. | [optional] 
**Region** | **string** | AWS region of the S3 bucket. | 
**StorageClass** | [**ObservabilityPipelineAmazonS3DestinationStorageClass**](ObservabilityPipelineAmazonS3DestinationStorageClass.md) |  | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineAmazonS3DestinationType**](ObservabilityPipelineAmazonS3DestinationType.md) |  | [default to AMAZON_S3]

## Methods

### NewObservabilityPipelineAmazonS3Destination

`func NewObservabilityPipelineAmazonS3Destination(bucket string, id string, inputs []string, region string, storageClass ObservabilityPipelineAmazonS3DestinationStorageClass, type_ ObservabilityPipelineAmazonS3DestinationType, ) *ObservabilityPipelineAmazonS3Destination`

NewObservabilityPipelineAmazonS3Destination instantiates a new ObservabilityPipelineAmazonS3Destination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineAmazonS3DestinationWithDefaults

`func NewObservabilityPipelineAmazonS3DestinationWithDefaults() *ObservabilityPipelineAmazonS3Destination`

NewObservabilityPipelineAmazonS3DestinationWithDefaults instantiates a new ObservabilityPipelineAmazonS3Destination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *ObservabilityPipelineAmazonS3Destination) GetAuth() ObservabilityPipelineAwsAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ObservabilityPipelineAmazonS3Destination) GetAuthOk() (*ObservabilityPipelineAwsAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ObservabilityPipelineAmazonS3Destination) SetAuth(v ObservabilityPipelineAwsAuth)`

SetAuth sets Auth field to given value.

### HasAuth

`func (o *ObservabilityPipelineAmazonS3Destination) HasAuth() bool`

HasAuth returns a boolean if a field has been set.

### GetBucket

`func (o *ObservabilityPipelineAmazonS3Destination) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *ObservabilityPipelineAmazonS3Destination) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *ObservabilityPipelineAmazonS3Destination) SetBucket(v string)`

SetBucket sets Bucket field to given value.


### GetId

`func (o *ObservabilityPipelineAmazonS3Destination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineAmazonS3Destination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineAmazonS3Destination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineAmazonS3Destination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineAmazonS3Destination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineAmazonS3Destination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetKeyPrefix

`func (o *ObservabilityPipelineAmazonS3Destination) GetKeyPrefix() string`

GetKeyPrefix returns the KeyPrefix field if non-nil, zero value otherwise.

### GetKeyPrefixOk

`func (o *ObservabilityPipelineAmazonS3Destination) GetKeyPrefixOk() (*string, bool)`

GetKeyPrefixOk returns a tuple with the KeyPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyPrefix

`func (o *ObservabilityPipelineAmazonS3Destination) SetKeyPrefix(v string)`

SetKeyPrefix sets KeyPrefix field to given value.

### HasKeyPrefix

`func (o *ObservabilityPipelineAmazonS3Destination) HasKeyPrefix() bool`

HasKeyPrefix returns a boolean if a field has been set.

### GetRegion

`func (o *ObservabilityPipelineAmazonS3Destination) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ObservabilityPipelineAmazonS3Destination) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ObservabilityPipelineAmazonS3Destination) SetRegion(v string)`

SetRegion sets Region field to given value.


### GetStorageClass

`func (o *ObservabilityPipelineAmazonS3Destination) GetStorageClass() ObservabilityPipelineAmazonS3DestinationStorageClass`

GetStorageClass returns the StorageClass field if non-nil, zero value otherwise.

### GetStorageClassOk

`func (o *ObservabilityPipelineAmazonS3Destination) GetStorageClassOk() (*ObservabilityPipelineAmazonS3DestinationStorageClass, bool)`

GetStorageClassOk returns a tuple with the StorageClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageClass

`func (o *ObservabilityPipelineAmazonS3Destination) SetStorageClass(v ObservabilityPipelineAmazonS3DestinationStorageClass)`

SetStorageClass sets StorageClass field to given value.


### GetTls

`func (o *ObservabilityPipelineAmazonS3Destination) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineAmazonS3Destination) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineAmazonS3Destination) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineAmazonS3Destination) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineAmazonS3Destination) GetType() ObservabilityPipelineAmazonS3DestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineAmazonS3Destination) GetTypeOk() (*ObservabilityPipelineAmazonS3DestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineAmazonS3Destination) SetType(v ObservabilityPipelineAmazonS3DestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


