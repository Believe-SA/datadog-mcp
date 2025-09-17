# SecurityMonitoringSignalStateUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**SecurityMonitoringSignalStateUpdateAttributes**](SecurityMonitoringSignalStateUpdateAttributes.md) |  | 
**Id** | Pointer to **interface{}** | The unique ID of the security signal. | [optional] 
**Type** | Pointer to [**SecurityMonitoringSignalMetadataType**](SecurityMonitoringSignalMetadataType.md) |  | [optional] [default to SIGNAL_METADATA]

## Methods

### NewSecurityMonitoringSignalStateUpdateData

`func NewSecurityMonitoringSignalStateUpdateData(attributes SecurityMonitoringSignalStateUpdateAttributes, ) *SecurityMonitoringSignalStateUpdateData`

NewSecurityMonitoringSignalStateUpdateData instantiates a new SecurityMonitoringSignalStateUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSignalStateUpdateDataWithDefaults

`func NewSecurityMonitoringSignalStateUpdateDataWithDefaults() *SecurityMonitoringSignalStateUpdateData`

NewSecurityMonitoringSignalStateUpdateDataWithDefaults instantiates a new SecurityMonitoringSignalStateUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SecurityMonitoringSignalStateUpdateData) GetAttributes() SecurityMonitoringSignalStateUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SecurityMonitoringSignalStateUpdateData) GetAttributesOk() (*SecurityMonitoringSignalStateUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SecurityMonitoringSignalStateUpdateData) SetAttributes(v SecurityMonitoringSignalStateUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *SecurityMonitoringSignalStateUpdateData) GetId() interface{}`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SecurityMonitoringSignalStateUpdateData) GetIdOk() (*interface{}, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SecurityMonitoringSignalStateUpdateData) SetId(v interface{})`

SetId sets Id field to given value.

### HasId

`func (o *SecurityMonitoringSignalStateUpdateData) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *SecurityMonitoringSignalStateUpdateData) SetIdNil(b bool)`

 SetIdNil sets the value for Id to be an explicit nil

### UnsetId
`func (o *SecurityMonitoringSignalStateUpdateData) UnsetId()`

UnsetId ensures that no value is present for Id, not even an explicit nil
### GetType

`func (o *SecurityMonitoringSignalStateUpdateData) GetType() SecurityMonitoringSignalMetadataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SecurityMonitoringSignalStateUpdateData) GetTypeOk() (*SecurityMonitoringSignalMetadataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SecurityMonitoringSignalStateUpdateData) SetType(v SecurityMonitoringSignalMetadataType)`

SetType sets Type field to given value.

### HasType

`func (o *SecurityMonitoringSignalStateUpdateData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


