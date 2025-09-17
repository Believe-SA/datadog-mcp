# SecurityMonitoringSignalTriageUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SecurityMonitoringSignalTriageAttributes**](SecurityMonitoringSignalTriageAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique ID of the security signal. | [optional] 
**Type** | Pointer to [**SecurityMonitoringSignalMetadataType**](SecurityMonitoringSignalMetadataType.md) |  | [optional] [default to SIGNAL_METADATA]

## Methods

### NewSecurityMonitoringSignalTriageUpdateData

`func NewSecurityMonitoringSignalTriageUpdateData() *SecurityMonitoringSignalTriageUpdateData`

NewSecurityMonitoringSignalTriageUpdateData instantiates a new SecurityMonitoringSignalTriageUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSignalTriageUpdateDataWithDefaults

`func NewSecurityMonitoringSignalTriageUpdateDataWithDefaults() *SecurityMonitoringSignalTriageUpdateData`

NewSecurityMonitoringSignalTriageUpdateDataWithDefaults instantiates a new SecurityMonitoringSignalTriageUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SecurityMonitoringSignalTriageUpdateData) GetAttributes() SecurityMonitoringSignalTriageAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SecurityMonitoringSignalTriageUpdateData) GetAttributesOk() (*SecurityMonitoringSignalTriageAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SecurityMonitoringSignalTriageUpdateData) SetAttributes(v SecurityMonitoringSignalTriageAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SecurityMonitoringSignalTriageUpdateData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SecurityMonitoringSignalTriageUpdateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SecurityMonitoringSignalTriageUpdateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SecurityMonitoringSignalTriageUpdateData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SecurityMonitoringSignalTriageUpdateData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SecurityMonitoringSignalTriageUpdateData) GetType() SecurityMonitoringSignalMetadataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SecurityMonitoringSignalTriageUpdateData) GetTypeOk() (*SecurityMonitoringSignalMetadataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SecurityMonitoringSignalTriageUpdateData) SetType(v SecurityMonitoringSignalMetadataType)`

SetType sets Type field to given value.

### HasType

`func (o *SecurityMonitoringSignalTriageUpdateData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


