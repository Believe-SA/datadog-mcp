# ObservabilityPipelineSocketDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Encoding** | [**ObservabilityPipelineSocketDestinationEncoding**](ObservabilityPipelineSocketDestinationEncoding.md) |  | 
**Framing** | [**ObservabilityPipelineSocketDestinationFraming**](ObservabilityPipelineSocketDestinationFraming.md) |  | 
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Mode** | [**ObservabilityPipelineSocketDestinationMode**](ObservabilityPipelineSocketDestinationMode.md) |  | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineSocketDestinationType**](ObservabilityPipelineSocketDestinationType.md) |  | [default to SOCKET]

## Methods

### NewObservabilityPipelineSocketDestination

`func NewObservabilityPipelineSocketDestination(encoding ObservabilityPipelineSocketDestinationEncoding, framing ObservabilityPipelineSocketDestinationFraming, id string, inputs []string, mode ObservabilityPipelineSocketDestinationMode, type_ ObservabilityPipelineSocketDestinationType, ) *ObservabilityPipelineSocketDestination`

NewObservabilityPipelineSocketDestination instantiates a new ObservabilityPipelineSocketDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSocketDestinationWithDefaults

`func NewObservabilityPipelineSocketDestinationWithDefaults() *ObservabilityPipelineSocketDestination`

NewObservabilityPipelineSocketDestinationWithDefaults instantiates a new ObservabilityPipelineSocketDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEncoding

`func (o *ObservabilityPipelineSocketDestination) GetEncoding() ObservabilityPipelineSocketDestinationEncoding`

GetEncoding returns the Encoding field if non-nil, zero value otherwise.

### GetEncodingOk

`func (o *ObservabilityPipelineSocketDestination) GetEncodingOk() (*ObservabilityPipelineSocketDestinationEncoding, bool)`

GetEncodingOk returns a tuple with the Encoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncoding

`func (o *ObservabilityPipelineSocketDestination) SetEncoding(v ObservabilityPipelineSocketDestinationEncoding)`

SetEncoding sets Encoding field to given value.


### GetFraming

`func (o *ObservabilityPipelineSocketDestination) GetFraming() ObservabilityPipelineSocketDestinationFraming`

GetFraming returns the Framing field if non-nil, zero value otherwise.

### GetFramingOk

`func (o *ObservabilityPipelineSocketDestination) GetFramingOk() (*ObservabilityPipelineSocketDestinationFraming, bool)`

GetFramingOk returns a tuple with the Framing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFraming

`func (o *ObservabilityPipelineSocketDestination) SetFraming(v ObservabilityPipelineSocketDestinationFraming)`

SetFraming sets Framing field to given value.


### GetId

`func (o *ObservabilityPipelineSocketDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSocketDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSocketDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineSocketDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineSocketDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineSocketDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetMode

`func (o *ObservabilityPipelineSocketDestination) GetMode() ObservabilityPipelineSocketDestinationMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ObservabilityPipelineSocketDestination) GetModeOk() (*ObservabilityPipelineSocketDestinationMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ObservabilityPipelineSocketDestination) SetMode(v ObservabilityPipelineSocketDestinationMode)`

SetMode sets Mode field to given value.


### GetTls

`func (o *ObservabilityPipelineSocketDestination) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineSocketDestination) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineSocketDestination) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineSocketDestination) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineSocketDestination) GetType() ObservabilityPipelineSocketDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSocketDestination) GetTypeOk() (*ObservabilityPipelineSocketDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSocketDestination) SetType(v ObservabilityPipelineSocketDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


