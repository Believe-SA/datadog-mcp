# ObservabilityPipelineSocketSource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Framing** | [**ObservabilityPipelineSocketSourceFraming**](ObservabilityPipelineSocketSourceFraming.md) |  | 
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (e.g., as input to downstream components). | 
**Mode** | [**ObservabilityPipelineSocketSourceMode**](ObservabilityPipelineSocketSourceMode.md) |  | 
**Tls** | Pointer to [**ObservabilityPipelineTls**](ObservabilityPipelineTls.md) |  | [optional] 
**Type** | [**ObservabilityPipelineSocketSourceType**](ObservabilityPipelineSocketSourceType.md) |  | [default to SOCKET]

## Methods

### NewObservabilityPipelineSocketSource

`func NewObservabilityPipelineSocketSource(framing ObservabilityPipelineSocketSourceFraming, id string, mode ObservabilityPipelineSocketSourceMode, type_ ObservabilityPipelineSocketSourceType, ) *ObservabilityPipelineSocketSource`

NewObservabilityPipelineSocketSource instantiates a new ObservabilityPipelineSocketSource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSocketSourceWithDefaults

`func NewObservabilityPipelineSocketSourceWithDefaults() *ObservabilityPipelineSocketSource`

NewObservabilityPipelineSocketSourceWithDefaults instantiates a new ObservabilityPipelineSocketSource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFraming

`func (o *ObservabilityPipelineSocketSource) GetFraming() ObservabilityPipelineSocketSourceFraming`

GetFraming returns the Framing field if non-nil, zero value otherwise.

### GetFramingOk

`func (o *ObservabilityPipelineSocketSource) GetFramingOk() (*ObservabilityPipelineSocketSourceFraming, bool)`

GetFramingOk returns a tuple with the Framing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFraming

`func (o *ObservabilityPipelineSocketSource) SetFraming(v ObservabilityPipelineSocketSourceFraming)`

SetFraming sets Framing field to given value.


### GetId

`func (o *ObservabilityPipelineSocketSource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSocketSource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSocketSource) SetId(v string)`

SetId sets Id field to given value.


### GetMode

`func (o *ObservabilityPipelineSocketSource) GetMode() ObservabilityPipelineSocketSourceMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ObservabilityPipelineSocketSource) GetModeOk() (*ObservabilityPipelineSocketSourceMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ObservabilityPipelineSocketSource) SetMode(v ObservabilityPipelineSocketSourceMode)`

SetMode sets Mode field to given value.


### GetTls

`func (o *ObservabilityPipelineSocketSource) GetTls() ObservabilityPipelineTls`

GetTls returns the Tls field if non-nil, zero value otherwise.

### GetTlsOk

`func (o *ObservabilityPipelineSocketSource) GetTlsOk() (*ObservabilityPipelineTls, bool)`

GetTlsOk returns a tuple with the Tls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTls

`func (o *ObservabilityPipelineSocketSource) SetTls(v ObservabilityPipelineTls)`

SetTls sets Tls field to given value.

### HasTls

`func (o *ObservabilityPipelineSocketSource) HasTls() bool`

HasTls returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineSocketSource) GetType() ObservabilityPipelineSocketSourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSocketSource) GetTypeOk() (*ObservabilityPipelineSocketSourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSocketSource) SetType(v ObservabilityPipelineSocketSourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


