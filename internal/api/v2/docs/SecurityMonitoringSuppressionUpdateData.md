# SecurityMonitoringSuppressionUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**SecurityMonitoringSuppressionUpdateAttributes**](SecurityMonitoringSuppressionUpdateAttributes.md) |  | 
**Type** | [**SecurityMonitoringSuppressionType**](SecurityMonitoringSuppressionType.md) |  | [default to SUPPRESSIONS]

## Methods

### NewSecurityMonitoringSuppressionUpdateData

`func NewSecurityMonitoringSuppressionUpdateData(attributes SecurityMonitoringSuppressionUpdateAttributes, type_ SecurityMonitoringSuppressionType, ) *SecurityMonitoringSuppressionUpdateData`

NewSecurityMonitoringSuppressionUpdateData instantiates a new SecurityMonitoringSuppressionUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSuppressionUpdateDataWithDefaults

`func NewSecurityMonitoringSuppressionUpdateDataWithDefaults() *SecurityMonitoringSuppressionUpdateData`

NewSecurityMonitoringSuppressionUpdateDataWithDefaults instantiates a new SecurityMonitoringSuppressionUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SecurityMonitoringSuppressionUpdateData) GetAttributes() SecurityMonitoringSuppressionUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SecurityMonitoringSuppressionUpdateData) GetAttributesOk() (*SecurityMonitoringSuppressionUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SecurityMonitoringSuppressionUpdateData) SetAttributes(v SecurityMonitoringSuppressionUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *SecurityMonitoringSuppressionUpdateData) GetType() SecurityMonitoringSuppressionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SecurityMonitoringSuppressionUpdateData) GetTypeOk() (*SecurityMonitoringSuppressionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SecurityMonitoringSuppressionUpdateData) SetType(v SecurityMonitoringSuppressionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


