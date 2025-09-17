# ObservabilityPipelineAmazonOpenSearchDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | [**ObservabilityPipelineAmazonOpenSearchDestinationAuth**](ObservabilityPipelineAmazonOpenSearchDestinationAuth.md) |  | 
**BulkIndex** | Pointer to **string** | The index to write logs to. | [optional] 
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**ObservabilityPipelineAmazonOpenSearchDestinationType**](ObservabilityPipelineAmazonOpenSearchDestinationType.md) |  | [default to AMAZON_OPENSEARCH]

## Methods

### NewObservabilityPipelineAmazonOpenSearchDestination

`func NewObservabilityPipelineAmazonOpenSearchDestination(auth ObservabilityPipelineAmazonOpenSearchDestinationAuth, id string, inputs []string, type_ ObservabilityPipelineAmazonOpenSearchDestinationType, ) *ObservabilityPipelineAmazonOpenSearchDestination`

NewObservabilityPipelineAmazonOpenSearchDestination instantiates a new ObservabilityPipelineAmazonOpenSearchDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineAmazonOpenSearchDestinationWithDefaults

`func NewObservabilityPipelineAmazonOpenSearchDestinationWithDefaults() *ObservabilityPipelineAmazonOpenSearchDestination`

NewObservabilityPipelineAmazonOpenSearchDestinationWithDefaults instantiates a new ObservabilityPipelineAmazonOpenSearchDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) GetAuth() ObservabilityPipelineAmazonOpenSearchDestinationAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) GetAuthOk() (*ObservabilityPipelineAmazonOpenSearchDestinationAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) SetAuth(v ObservabilityPipelineAmazonOpenSearchDestinationAuth)`

SetAuth sets Auth field to given value.


### GetBulkIndex

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) GetBulkIndex() string`

GetBulkIndex returns the BulkIndex field if non-nil, zero value otherwise.

### GetBulkIndexOk

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) GetBulkIndexOk() (*string, bool)`

GetBulkIndexOk returns a tuple with the BulkIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBulkIndex

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) SetBulkIndex(v string)`

SetBulkIndex sets BulkIndex field to given value.

### HasBulkIndex

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) HasBulkIndex() bool`

HasBulkIndex returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) GetType() ObservabilityPipelineAmazonOpenSearchDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) GetTypeOk() (*ObservabilityPipelineAmazonOpenSearchDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineAmazonOpenSearchDestination) SetType(v ObservabilityPipelineAmazonOpenSearchDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


