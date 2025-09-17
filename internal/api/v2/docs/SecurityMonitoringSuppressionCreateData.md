# SecurityMonitoringSuppressionCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**SecurityMonitoringSuppressionCreateAttributes**](SecurityMonitoringSuppressionCreateAttributes.md) |  | 
**Type** | [**SecurityMonitoringSuppressionType**](SecurityMonitoringSuppressionType.md) |  | [default to SUPPRESSIONS]

## Methods

### NewSecurityMonitoringSuppressionCreateData

`func NewSecurityMonitoringSuppressionCreateData(attributes SecurityMonitoringSuppressionCreateAttributes, type_ SecurityMonitoringSuppressionType, ) *SecurityMonitoringSuppressionCreateData`

NewSecurityMonitoringSuppressionCreateData instantiates a new SecurityMonitoringSuppressionCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSuppressionCreateDataWithDefaults

`func NewSecurityMonitoringSuppressionCreateDataWithDefaults() *SecurityMonitoringSuppressionCreateData`

NewSecurityMonitoringSuppressionCreateDataWithDefaults instantiates a new SecurityMonitoringSuppressionCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SecurityMonitoringSuppressionCreateData) GetAttributes() SecurityMonitoringSuppressionCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SecurityMonitoringSuppressionCreateData) GetAttributesOk() (*SecurityMonitoringSuppressionCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SecurityMonitoringSuppressionCreateData) SetAttributes(v SecurityMonitoringSuppressionCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *SecurityMonitoringSuppressionCreateData) GetType() SecurityMonitoringSuppressionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SecurityMonitoringSuppressionCreateData) GetTypeOk() (*SecurityMonitoringSuppressionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SecurityMonitoringSuppressionCreateData) SetType(v SecurityMonitoringSuppressionType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


