# ObservabilityPipelineGoogleCloudStorageDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Acl** | [**ObservabilityPipelineGoogleCloudStorageDestinationAcl**](ObservabilityPipelineGoogleCloudStorageDestinationAcl.md) |  | 
**Auth** | [**ObservabilityPipelineGcpAuth**](ObservabilityPipelineGcpAuth.md) |  | 
**Bucket** | **string** | Name of the GCS bucket. | 
**Id** | **string** | Unique identifier for the destination component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**KeyPrefix** | Pointer to **string** | Optional prefix for object keys within the GCS bucket. | [optional] 
**Metadata** | Pointer to [**[]ObservabilityPipelineMetadataEntry**](ObservabilityPipelineMetadataEntry.md) | Custom metadata to attach to each object uploaded to the GCS bucket. | [optional] 
**StorageClass** | [**ObservabilityPipelineGoogleCloudStorageDestinationStorageClass**](ObservabilityPipelineGoogleCloudStorageDestinationStorageClass.md) |  | 
**Type** | [**ObservabilityPipelineGoogleCloudStorageDestinationType**](ObservabilityPipelineGoogleCloudStorageDestinationType.md) |  | [default to GOOGLE_CLOUD_STORAGE]

## Methods

### NewObservabilityPipelineGoogleCloudStorageDestination

`func NewObservabilityPipelineGoogleCloudStorageDestination(acl ObservabilityPipelineGoogleCloudStorageDestinationAcl, auth ObservabilityPipelineGcpAuth, bucket string, id string, inputs []string, storageClass ObservabilityPipelineGoogleCloudStorageDestinationStorageClass, type_ ObservabilityPipelineGoogleCloudStorageDestinationType, ) *ObservabilityPipelineGoogleCloudStorageDestination`

NewObservabilityPipelineGoogleCloudStorageDestination instantiates a new ObservabilityPipelineGoogleCloudStorageDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineGoogleCloudStorageDestinationWithDefaults

`func NewObservabilityPipelineGoogleCloudStorageDestinationWithDefaults() *ObservabilityPipelineGoogleCloudStorageDestination`

NewObservabilityPipelineGoogleCloudStorageDestinationWithDefaults instantiates a new ObservabilityPipelineGoogleCloudStorageDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAcl

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetAcl() ObservabilityPipelineGoogleCloudStorageDestinationAcl`

GetAcl returns the Acl field if non-nil, zero value otherwise.

### GetAclOk

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetAclOk() (*ObservabilityPipelineGoogleCloudStorageDestinationAcl, bool)`

GetAclOk returns a tuple with the Acl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcl

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) SetAcl(v ObservabilityPipelineGoogleCloudStorageDestinationAcl)`

SetAcl sets Acl field to given value.


### GetAuth

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetAuth() ObservabilityPipelineGcpAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetAuthOk() (*ObservabilityPipelineGcpAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) SetAuth(v ObservabilityPipelineGcpAuth)`

SetAuth sets Auth field to given value.


### GetBucket

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) SetBucket(v string)`

SetBucket sets Bucket field to given value.


### GetId

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetKeyPrefix

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetKeyPrefix() string`

GetKeyPrefix returns the KeyPrefix field if non-nil, zero value otherwise.

### GetKeyPrefixOk

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetKeyPrefixOk() (*string, bool)`

GetKeyPrefixOk returns a tuple with the KeyPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyPrefix

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) SetKeyPrefix(v string)`

SetKeyPrefix sets KeyPrefix field to given value.

### HasKeyPrefix

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) HasKeyPrefix() bool`

HasKeyPrefix returns a boolean if a field has been set.

### GetMetadata

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetMetadata() []ObservabilityPipelineMetadataEntry`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetMetadataOk() (*[]ObservabilityPipelineMetadataEntry, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) SetMetadata(v []ObservabilityPipelineMetadataEntry)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### GetStorageClass

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetStorageClass() ObservabilityPipelineGoogleCloudStorageDestinationStorageClass`

GetStorageClass returns the StorageClass field if non-nil, zero value otherwise.

### GetStorageClassOk

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetStorageClassOk() (*ObservabilityPipelineGoogleCloudStorageDestinationStorageClass, bool)`

GetStorageClassOk returns a tuple with the StorageClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageClass

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) SetStorageClass(v ObservabilityPipelineGoogleCloudStorageDestinationStorageClass)`

SetStorageClass sets StorageClass field to given value.


### GetType

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetType() ObservabilityPipelineGoogleCloudStorageDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) GetTypeOk() (*ObservabilityPipelineGoogleCloudStorageDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineGoogleCloudStorageDestination) SetType(v ObservabilityPipelineGoogleCloudStorageDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


