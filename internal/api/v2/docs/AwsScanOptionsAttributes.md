# AwsScanOptionsAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Lambda** | Pointer to **bool** | Indicates if scanning of Lambda functions is enabled. | [optional] 
**SensitiveData** | Pointer to **bool** | Indicates if scanning for sensitive data is enabled. | [optional] 
**VulnContainersOs** | Pointer to **bool** | Indicates if scanning for vulnerabilities in containers is enabled. | [optional] 
**VulnHostOs** | Pointer to **bool** | Indicates if scanning for vulnerabilities in hosts is enabled. | [optional] 

## Methods

### NewAwsScanOptionsAttributes

`func NewAwsScanOptionsAttributes() *AwsScanOptionsAttributes`

NewAwsScanOptionsAttributes instantiates a new AwsScanOptionsAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsScanOptionsAttributesWithDefaults

`func NewAwsScanOptionsAttributesWithDefaults() *AwsScanOptionsAttributes`

NewAwsScanOptionsAttributesWithDefaults instantiates a new AwsScanOptionsAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLambda

`func (o *AwsScanOptionsAttributes) GetLambda() bool`

GetLambda returns the Lambda field if non-nil, zero value otherwise.

### GetLambdaOk

`func (o *AwsScanOptionsAttributes) GetLambdaOk() (*bool, bool)`

GetLambdaOk returns a tuple with the Lambda field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLambda

`func (o *AwsScanOptionsAttributes) SetLambda(v bool)`

SetLambda sets Lambda field to given value.

### HasLambda

`func (o *AwsScanOptionsAttributes) HasLambda() bool`

HasLambda returns a boolean if a field has been set.

### GetSensitiveData

`func (o *AwsScanOptionsAttributes) GetSensitiveData() bool`

GetSensitiveData returns the SensitiveData field if non-nil, zero value otherwise.

### GetSensitiveDataOk

`func (o *AwsScanOptionsAttributes) GetSensitiveDataOk() (*bool, bool)`

GetSensitiveDataOk returns a tuple with the SensitiveData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSensitiveData

`func (o *AwsScanOptionsAttributes) SetSensitiveData(v bool)`

SetSensitiveData sets SensitiveData field to given value.

### HasSensitiveData

`func (o *AwsScanOptionsAttributes) HasSensitiveData() bool`

HasSensitiveData returns a boolean if a field has been set.

### GetVulnContainersOs

`func (o *AwsScanOptionsAttributes) GetVulnContainersOs() bool`

GetVulnContainersOs returns the VulnContainersOs field if non-nil, zero value otherwise.

### GetVulnContainersOsOk

`func (o *AwsScanOptionsAttributes) GetVulnContainersOsOk() (*bool, bool)`

GetVulnContainersOsOk returns a tuple with the VulnContainersOs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVulnContainersOs

`func (o *AwsScanOptionsAttributes) SetVulnContainersOs(v bool)`

SetVulnContainersOs sets VulnContainersOs field to given value.

### HasVulnContainersOs

`func (o *AwsScanOptionsAttributes) HasVulnContainersOs() bool`

HasVulnContainersOs returns a boolean if a field has been set.

### GetVulnHostOs

`func (o *AwsScanOptionsAttributes) GetVulnHostOs() bool`

GetVulnHostOs returns the VulnHostOs field if non-nil, zero value otherwise.

### GetVulnHostOsOk

`func (o *AwsScanOptionsAttributes) GetVulnHostOsOk() (*bool, bool)`

GetVulnHostOsOk returns a tuple with the VulnHostOs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVulnHostOs

`func (o *AwsScanOptionsAttributes) SetVulnHostOs(v bool)`

SetVulnHostOs sets VulnHostOs field to given value.

### HasVulnHostOs

`func (o *AwsScanOptionsAttributes) HasVulnHostOs() bool`

HasVulnHostOs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


