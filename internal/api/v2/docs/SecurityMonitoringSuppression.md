# SecurityMonitoringSuppression

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SecurityMonitoringSuppressionAttributes**](SecurityMonitoringSuppressionAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the suppression rule. | [optional] 
**Type** | Pointer to [**SecurityMonitoringSuppressionType**](SecurityMonitoringSuppressionType.md) |  | [optional] [default to SUPPRESSIONS]

## Methods

### NewSecurityMonitoringSuppression

`func NewSecurityMonitoringSuppression() *SecurityMonitoringSuppression`

NewSecurityMonitoringSuppression instantiates a new SecurityMonitoringSuppression object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSuppressionWithDefaults

`func NewSecurityMonitoringSuppressionWithDefaults() *SecurityMonitoringSuppression`

NewSecurityMonitoringSuppressionWithDefaults instantiates a new SecurityMonitoringSuppression object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SecurityMonitoringSuppression) GetAttributes() SecurityMonitoringSuppressionAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SecurityMonitoringSuppression) GetAttributesOk() (*SecurityMonitoringSuppressionAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SecurityMonitoringSuppression) SetAttributes(v SecurityMonitoringSuppressionAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SecurityMonitoringSuppression) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SecurityMonitoringSuppression) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SecurityMonitoringSuppression) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SecurityMonitoringSuppression) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SecurityMonitoringSuppression) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *SecurityMonitoringSuppression) GetType() SecurityMonitoringSuppressionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SecurityMonitoringSuppression) GetTypeOk() (*SecurityMonitoringSuppressionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SecurityMonitoringSuppression) SetType(v SecurityMonitoringSuppressionType)`

SetType sets Type field to given value.

### HasType

`func (o *SecurityMonitoringSuppression) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


