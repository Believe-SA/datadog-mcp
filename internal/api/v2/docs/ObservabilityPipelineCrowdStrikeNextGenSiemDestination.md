# ObservabilityPipelineCrowdStrikeNextGenSiemDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compression** | Pointer to [**ObservabilityPipelineCrowdStrikeNextGenSiemDestinationCompression**](ObservabilityPipelineCrowdStrikeNextGenSiemDestinationCompression.md) |  | [optional] 
**Encoding** | [**ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding**](ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding.md) |  | 
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType**](ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType.md) |  | [default to CROWDSTRIKE_NEXT_GEN_SIEM]

## Methods

### NewObservabilityPipelineCrowdStrikeNextGenSiemDestination

`func NewObservabilityPipelineCrowdStrikeNextGenSiemDestination(encoding ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding, id string, inputs []string, type_ ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType, ) *ObservabilityPipelineCrowdStrikeNextGenSiemDestination`

NewObservabilityPipelineCrowdStrikeNextGenSiemDestination instantiates a new ObservabilityPipelineCrowdStrikeNextGenSiemDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineCrowdStrikeNextGenSiemDestinationWithDefaults

`func NewObservabilityPipelineCrowdStrikeNextGenSiemDestinationWithDefaults() *ObservabilityPipelineCrowdStrikeNextGenSiemDestination`

NewObservabilityPipelineCrowdStrikeNextGenSiemDestinationWithDefaults instantiates a new ObservabilityPipelineCrowdStrikeNextGenSiemDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompression

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetCompression() ObservabilityPipelineCrowdStrikeNextGenSiemDestinationCompression`

GetCompression returns the Compression field if non-nil, zero value otherwise.

### GetCompressionOk

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetCompressionOk() (*ObservabilityPipelineCrowdStrikeNextGenSiemDestinationCompression, bool)`

GetCompressionOk returns a tuple with the Compression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompression

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) SetCompression(v ObservabilityPipelineCrowdStrikeNextGenSiemDestinationCompression)`

SetCompression sets Compression field to given value.

### HasCompression

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) HasCompression() bool`

HasCompression returns a boolean if a field has been set.

### GetEncoding

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetEncoding() ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding`

GetEncoding returns the Encoding field if non-nil, zero value otherwise.

### GetEncodingOk

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetEncodingOk() (*ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding, bool)`

GetEncodingOk returns a tuple with the Encoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncoding

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) SetEncoding(v ObservabilityPipelineCrowdStrikeNextGenSiemDestinationEncoding)`

SetEncoding sets Encoding field to given value.


### GetId

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetTls

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetType() ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) GetTypeOk() (*ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineCrowdStrikeNextGenSiemDestination) SetType(v ObservabilityPipelineCrowdStrikeNextGenSiemDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


