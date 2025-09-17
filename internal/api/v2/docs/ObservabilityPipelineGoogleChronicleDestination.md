# ObservabilityPipelineGoogleChronicleDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | [**ObservabilityPipelineGcpAuth**](ObservabilityPipelineGcpAuth.md) |  | 
**CustomerId** | **string** | The Google Chronicle customer ID. | 
**Encoding** | Pointer to [**ObservabilityPipelineGoogleChronicleDestinationEncoding**](ObservabilityPipelineGoogleChronicleDestinationEncoding.md) |  | [optional] 
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**LogType** | Pointer to **string** | The log type metadata associated with the Chronicle destination. | [optional] 
**Type** | [**ObservabilityPipelineGoogleChronicleDestinationType**](ObservabilityPipelineGoogleChronicleDestinationType.md) |  | [default to GOOGLE_CHRONICLE]

## Methods

### NewObservabilityPipelineGoogleChronicleDestination

`func NewObservabilityPipelineGoogleChronicleDestination(auth ObservabilityPipelineGcpAuth, customerId string, id string, inputs []string, type_ ObservabilityPipelineGoogleChronicleDestinationType, ) *ObservabilityPipelineGoogleChronicleDestination`

NewObservabilityPipelineGoogleChronicleDestination instantiates a new ObservabilityPipelineGoogleChronicleDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineGoogleChronicleDestinationWithDefaults

`func NewObservabilityPipelineGoogleChronicleDestinationWithDefaults() *ObservabilityPipelineGoogleChronicleDestination`

NewObservabilityPipelineGoogleChronicleDestinationWithDefaults instantiates a new ObservabilityPipelineGoogleChronicleDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetAuth() ObservabilityPipelineGcpAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetAuthOk() (*ObservabilityPipelineGcpAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *ObservabilityPipelineGoogleChronicleDestination) SetAuth(v ObservabilityPipelineGcpAuth)`

SetAuth sets Auth field to given value.


### GetCustomerId

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetCustomerId() string`

GetCustomerId returns the CustomerId field if non-nil, zero value otherwise.

### GetCustomerIdOk

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetCustomerIdOk() (*string, bool)`

GetCustomerIdOk returns a tuple with the CustomerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerId

`func (o *ObservabilityPipelineGoogleChronicleDestination) SetCustomerId(v string)`

SetCustomerId sets CustomerId field to given value.


### GetEncoding

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetEncoding() ObservabilityPipelineGoogleChronicleDestinationEncoding`

GetEncoding returns the Encoding field if non-nil, zero value otherwise.

### GetEncodingOk

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetEncodingOk() (*ObservabilityPipelineGoogleChronicleDestinationEncoding, bool)`

GetEncodingOk returns a tuple with the Encoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncoding

`func (o *ObservabilityPipelineGoogleChronicleDestination) SetEncoding(v ObservabilityPipelineGoogleChronicleDestinationEncoding)`

SetEncoding sets Encoding field to given value.

### HasEncoding

`func (o *ObservabilityPipelineGoogleChronicleDestination) HasEncoding() bool`

HasEncoding returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineGoogleChronicleDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineGoogleChronicleDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetLogType

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetLogType() string`

GetLogType returns the LogType field if non-nil, zero value otherwise.

### GetLogTypeOk

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetLogTypeOk() (*string, bool)`

GetLogTypeOk returns a tuple with the LogType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogType

`func (o *ObservabilityPipelineGoogleChronicleDestination) SetLogType(v string)`

SetLogType sets LogType field to given value.

### HasLogType

`func (o *ObservabilityPipelineGoogleChronicleDestination) HasLogType() bool`

HasLogType returns a boolean if a field has been set.

### GetType

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetType() ObservabilityPipelineGoogleChronicleDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineGoogleChronicleDestination) GetTypeOk() (*ObservabilityPipelineGoogleChronicleDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineGoogleChronicleDestination) SetType(v ObservabilityPipelineGoogleChronicleDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


