# ObservabilityPipelineAmazonSecurityLakeDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | Pointer to [**ObservabilityPipelineAwsAuth**](ObservabilityPipelineAwsAuth.md) |  | [optional] 
**Bucket** | **string** | Name of the Amazon S3 bucket in Security Lake (3-63 characters). | 
**CustomSourceName** | **string** | Custom source name for the logs in Security Lake. | 
**Id** | **string** | Unique identifier for the destination component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Region** | **string** | AWS region of the S3 bucket. | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineAmazonSecurityLakeDestinationType**](ObservabilityPipelineAmazonSecurityLakeDestinationType.md) |  | [default to AMAZON_SECURITY_LAKE]

## Methods

### NewObservabilityPipelineAmazonSecurityLakeDestination

`func NewObservabilityPipelineAmazonSecurityLakeDestination(bucket string, customSourceName string, id string, inputs []string, region string, type_ ObservabilityPipelineAmazonSecurityLakeDestinationType, ) *ObservabilityPipelineAmazonSecurityLakeDestination`

NewObservabilityPipelineAmazonSecurityLakeDestination instantiates a new ObservabilityPipelineAmazonSecurityLakeDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineAmazonSecurityLakeDestinationWithDefaults

`func NewObservabilityPipelineAmazonSecurityLakeDestinationWithDefaults() *ObservabilityPipelineAmazonSecurityLakeDestination`

NewObservabilityPipelineAmazonSecurityLakeDestinationWithDefaults instantiates a new ObservabilityPipelineAmazonSecurityLakeDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetAuth() ObservabilityPipelineAwsAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetAuthOk() (*ObservabilityPipelineAwsAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) SetAuth(v ObservabilityPipelineAwsAuth)`

SetAuth sets Auth field to given value.

### HasAuth

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) HasAuth() bool`

HasAuth returns a boolean if a field has been set.

### GetBucket

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) SetBucket(v string)`

SetBucket sets Bucket field to given value.


### GetCustomSourceName

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetCustomSourceName() string`

GetCustomSourceName returns the CustomSourceName field if non-nil, zero value otherwise.

### GetCustomSourceNameOk

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetCustomSourceNameOk() (*string, bool)`

GetCustomSourceNameOk returns a tuple with the CustomSourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomSourceName

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) SetCustomSourceName(v string)`

SetCustomSourceName sets CustomSourceName field to given value.


### GetId

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetRegion

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) SetRegion(v string)`

SetRegion sets Region field to given value.


### GetTls

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetType() ObservabilityPipelineAmazonSecurityLakeDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) GetTypeOk() (*ObservabilityPipelineAmazonSecurityLakeDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineAmazonSecurityLakeDestination) SetType(v ObservabilityPipelineAmazonSecurityLakeDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


