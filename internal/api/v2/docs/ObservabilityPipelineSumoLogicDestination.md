# ObservabilityPipelineSumoLogicDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Encoding** | Pointer to [**ObservabilityPipelineSumoLogicDestinationEncoding**](ObservabilityPipelineSumoLogicDestinationEncoding.md) |  | [optional] 
**HeaderCustomFields** | Pointer to [**[]ObservabilityPipelineSumoLogicDestinationHeaderCustomFieldsItem**](ObservabilityPipelineSumoLogicDestinationHeaderCustomFieldsItem.md) | A list of custom headers to include in the request to Sumo Logic. | [optional] 
**HeaderHostName** | Pointer to **string** | Optional override for the host name header. | [optional] 
**HeaderSourceCategory** | Pointer to **string** | Optional override for the source category header. | [optional] 
**HeaderSourceName** | Pointer to **string** | Optional override for the source name header. | [optional] 
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**ObservabilityPipelineSumoLogicDestinationType**](ObservabilityPipelineSumoLogicDestinationType.md) |  | [default to SUMO_LOGIC]

## Methods

### NewObservabilityPipelineSumoLogicDestination

`func NewObservabilityPipelineSumoLogicDestination(id string, inputs []string, type_ ObservabilityPipelineSumoLogicDestinationType, ) *ObservabilityPipelineSumoLogicDestination`

NewObservabilityPipelineSumoLogicDestination instantiates a new ObservabilityPipelineSumoLogicDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineSumoLogicDestinationWithDefaults

`func NewObservabilityPipelineSumoLogicDestinationWithDefaults() *ObservabilityPipelineSumoLogicDestination`

NewObservabilityPipelineSumoLogicDestinationWithDefaults instantiates a new ObservabilityPipelineSumoLogicDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEncoding

`func (o *ObservabilityPipelineSumoLogicDestination) GetEncoding() ObservabilityPipelineSumoLogicDestinationEncoding`

GetEncoding returns the Encoding field if non-nil, zero value otherwise.

### GetEncodingOk

`func (o *ObservabilityPipelineSumoLogicDestination) GetEncodingOk() (*ObservabilityPipelineSumoLogicDestinationEncoding, bool)`

GetEncodingOk returns a tuple with the Encoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncoding

`func (o *ObservabilityPipelineSumoLogicDestination) SetEncoding(v ObservabilityPipelineSumoLogicDestinationEncoding)`

SetEncoding sets Encoding field to given value.

### HasEncoding

`func (o *ObservabilityPipelineSumoLogicDestination) HasEncoding() bool`

HasEncoding returns a boolean if a field has been set.

### GetHeaderCustomFields

`func (o *ObservabilityPipelineSumoLogicDestination) GetHeaderCustomFields() []ObservabilityPipelineSumoLogicDestinationHeaderCustomFieldsItem`

GetHeaderCustomFields returns the HeaderCustomFields field if non-nil, zero value otherwise.

### GetHeaderCustomFieldsOk

`func (o *ObservabilityPipelineSumoLogicDestination) GetHeaderCustomFieldsOk() (*[]ObservabilityPipelineSumoLogicDestinationHeaderCustomFieldsItem, bool)`

GetHeaderCustomFieldsOk returns a tuple with the HeaderCustomFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderCustomFields

`func (o *ObservabilityPipelineSumoLogicDestination) SetHeaderCustomFields(v []ObservabilityPipelineSumoLogicDestinationHeaderCustomFieldsItem)`

SetHeaderCustomFields sets HeaderCustomFields field to given value.

### HasHeaderCustomFields

`func (o *ObservabilityPipelineSumoLogicDestination) HasHeaderCustomFields() bool`

HasHeaderCustomFields returns a boolean if a field has been set.

### GetHeaderHostName

`func (o *ObservabilityPipelineSumoLogicDestination) GetHeaderHostName() string`

GetHeaderHostName returns the HeaderHostName field if non-nil, zero value otherwise.

### GetHeaderHostNameOk

`func (o *ObservabilityPipelineSumoLogicDestination) GetHeaderHostNameOk() (*string, bool)`

GetHeaderHostNameOk returns a tuple with the HeaderHostName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderHostName

`func (o *ObservabilityPipelineSumoLogicDestination) SetHeaderHostName(v string)`

SetHeaderHostName sets HeaderHostName field to given value.

### HasHeaderHostName

`func (o *ObservabilityPipelineSumoLogicDestination) HasHeaderHostName() bool`

HasHeaderHostName returns a boolean if a field has been set.

### GetHeaderSourceCategory

`func (o *ObservabilityPipelineSumoLogicDestination) GetHeaderSourceCategory() string`

GetHeaderSourceCategory returns the HeaderSourceCategory field if non-nil, zero value otherwise.

### GetHeaderSourceCategoryOk

`func (o *ObservabilityPipelineSumoLogicDestination) GetHeaderSourceCategoryOk() (*string, bool)`

GetHeaderSourceCategoryOk returns a tuple with the HeaderSourceCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderSourceCategory

`func (o *ObservabilityPipelineSumoLogicDestination) SetHeaderSourceCategory(v string)`

SetHeaderSourceCategory sets HeaderSourceCategory field to given value.

### HasHeaderSourceCategory

`func (o *ObservabilityPipelineSumoLogicDestination) HasHeaderSourceCategory() bool`

HasHeaderSourceCategory returns a boolean if a field has been set.

### GetHeaderSourceName

`func (o *ObservabilityPipelineSumoLogicDestination) GetHeaderSourceName() string`

GetHeaderSourceName returns the HeaderSourceName field if non-nil, zero value otherwise.

### GetHeaderSourceNameOk

`func (o *ObservabilityPipelineSumoLogicDestination) GetHeaderSourceNameOk() (*string, bool)`

GetHeaderSourceNameOk returns a tuple with the HeaderSourceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderSourceName

`func (o *ObservabilityPipelineSumoLogicDestination) SetHeaderSourceName(v string)`

SetHeaderSourceName sets HeaderSourceName field to given value.

### HasHeaderSourceName

`func (o *ObservabilityPipelineSumoLogicDestination) HasHeaderSourceName() bool`

HasHeaderSourceName returns a boolean if a field has been set.

### GetId

`func (o *ObservabilityPipelineSumoLogicDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineSumoLogicDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineSumoLogicDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *ObservabilityPipelineSumoLogicDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineSumoLogicDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineSumoLogicDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineSumoLogicDestination) GetType() ObservabilityPipelineSumoLogicDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineSumoLogicDestination) GetTypeOk() (*ObservabilityPipelineSumoLogicDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineSumoLogicDestination) SetType(v ObservabilityPipelineSumoLogicDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


