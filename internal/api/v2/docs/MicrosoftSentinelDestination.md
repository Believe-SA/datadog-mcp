# MicrosoftSentinelDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientId** | **string** | Azure AD client ID used for authentication. | 
**DcrImmutableId** | **string** | The immutable ID of the Data Collection Rule (DCR). | 
**Id** | **string** | The unique identifier for this component. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Table** | **string** | The name of the Log Analytics table where logs are sent. | 
**TenantId** | **string** | Azure AD tenant ID. | 
**Type** | [**MicrosoftSentinelDestinationType**](MicrosoftSentinelDestinationType.md) |  | [default to MICROSOFT_SENTINEL]

## Methods

### NewMicrosoftSentinelDestination

`func NewMicrosoftSentinelDestination(clientId string, dcrImmutableId string, id string, inputs []string, table string, tenantId string, type_ MicrosoftSentinelDestinationType, ) *MicrosoftSentinelDestination`

NewMicrosoftSentinelDestination instantiates a new MicrosoftSentinelDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMicrosoftSentinelDestinationWithDefaults

`func NewMicrosoftSentinelDestinationWithDefaults() *MicrosoftSentinelDestination`

NewMicrosoftSentinelDestinationWithDefaults instantiates a new MicrosoftSentinelDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientId

`func (o *MicrosoftSentinelDestination) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *MicrosoftSentinelDestination) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *MicrosoftSentinelDestination) SetClientId(v string)`

SetClientId sets ClientId field to given value.


### GetDcrImmutableId

`func (o *MicrosoftSentinelDestination) GetDcrImmutableId() string`

GetDcrImmutableId returns the DcrImmutableId field if non-nil, zero value otherwise.

### GetDcrImmutableIdOk

`func (o *MicrosoftSentinelDestination) GetDcrImmutableIdOk() (*string, bool)`

GetDcrImmutableIdOk returns a tuple with the DcrImmutableId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDcrImmutableId

`func (o *MicrosoftSentinelDestination) SetDcrImmutableId(v string)`

SetDcrImmutableId sets DcrImmutableId field to given value.


### GetId

`func (o *MicrosoftSentinelDestination) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MicrosoftSentinelDestination) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MicrosoftSentinelDestination) SetId(v string)`

SetId sets Id field to given value.


### GetInputs

`func (o *MicrosoftSentinelDestination) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *MicrosoftSentinelDestination) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *MicrosoftSentinelDestination) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetTable

`func (o *MicrosoftSentinelDestination) GetTable() string`

GetTable returns the Table field if non-nil, zero value otherwise.

### GetTableOk

`func (o *MicrosoftSentinelDestination) GetTableOk() (*string, bool)`

GetTableOk returns a tuple with the Table field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTable

`func (o *MicrosoftSentinelDestination) SetTable(v string)`

SetTable sets Table field to given value.


### GetTenantId

`func (o *MicrosoftSentinelDestination) GetTenantId() string`

GetTenantId returns the TenantId field if non-nil, zero value otherwise.

### GetTenantIdOk

`func (o *MicrosoftSentinelDestination) GetTenantIdOk() (*string, bool)`

GetTenantIdOk returns a tuple with the TenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantId

`func (o *MicrosoftSentinelDestination) SetTenantId(v string)`

SetTenantId sets TenantId field to given value.


### GetType

`func (o *MicrosoftSentinelDestination) GetType() MicrosoftSentinelDestinationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MicrosoftSentinelDestination) GetTypeOk() (*MicrosoftSentinelDestinationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MicrosoftSentinelDestination) SetType(v MicrosoftSentinelDestinationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


