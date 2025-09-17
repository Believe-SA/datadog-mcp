# SensitiveDataScannerRuleResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SensitiveDataScannerRuleAttributes**](SensitiveDataScannerRuleAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | ID of the rule. | [optional] 
**Relationships** | Pointer to [**SensitiveDataScannerRuleRelationships**](SensitiveDataScannerRuleRelationships.md) |  | [optional] 
**Type** | Pointer to [**SensitiveDataScannerRuleType**](SensitiveDataScannerRuleType.md) |  | [optional] [default to SENSITIVE_DATA_SCANNER_RULE]

## Methods

### NewSensitiveDataScannerRuleResponse

`func NewSensitiveDataScannerRuleResponse() *SensitiveDataScannerRuleResponse`

NewSensitiveDataScannerRuleResponse instantiates a new SensitiveDataScannerRuleResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSensitiveDataScannerRuleResponseWithDefaults

`func NewSensitiveDataScannerRuleResponseWithDefaults() *SensitiveDataScannerRuleResponse`

NewSensitiveDataScannerRuleResponseWithDefaults instantiates a new SensitiveDataScannerRuleResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *SensitiveDataScannerRuleResponse) GetAttributes() SensitiveDataScannerRuleAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *SensitiveDataScannerRuleResponse) GetAttributesOk() (*SensitiveDataScannerRuleAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *SensitiveDataScannerRuleResponse) SetAttributes(v SensitiveDataScannerRuleAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *SensitiveDataScannerRuleResponse) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *SensitiveDataScannerRuleResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SensitiveDataScannerRuleResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SensitiveDataScannerRuleResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SensitiveDataScannerRuleResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *SensitiveDataScannerRuleResponse) GetRelationships() SensitiveDataScannerRuleRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *SensitiveDataScannerRuleResponse) GetRelationshipsOk() (*SensitiveDataScannerRuleRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *SensitiveDataScannerRuleResponse) SetRelationships(v SensitiveDataScannerRuleRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *SensitiveDataScannerRuleResponse) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *SensitiveDataScannerRuleResponse) GetType() SensitiveDataScannerRuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SensitiveDataScannerRuleResponse) GetTypeOk() (*SensitiveDataScannerRuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SensitiveDataScannerRuleResponse) SetType(v SensitiveDataScannerRuleType)`

SetType sets Type field to given value.

### HasType

`func (o *SensitiveDataScannerRuleResponse) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


