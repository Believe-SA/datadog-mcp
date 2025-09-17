# AwsScanOptionsCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Lambda** | **bool** | Indicates if scanning of Lambda functions is enabled. | 
**SensitiveData** | **bool** | Indicates if scanning for sensitive data is enabled. | 
**VulnContainersOs** | **bool** | Indicates if scanning for vulnerabilities in containers is enabled. | 
**VulnHostOs** | **bool** | Indicates if scanning for vulnerabilities in hosts is enabled. | 

## Methods

### NewAwsScanOptionsCreateAttributes

`func NewAwsScanOptionsCreateAttributes(lambda bool, sensitiveData bool, vulnContainersOs bool, vulnHostOs bool, ) *AwsScanOptionsCreateAttributes`

NewAwsScanOptionsCreateAttributes instantiates a new AwsScanOptionsCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsScanOptionsCreateAttributesWithDefaults

`func NewAwsScanOptionsCreateAttributesWithDefaults() *AwsScanOptionsCreateAttributes`

NewAwsScanOptionsCreateAttributesWithDefaults instantiates a new AwsScanOptionsCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLambda

`func (o *AwsScanOptionsCreateAttributes) GetLambda() bool`

GetLambda returns the Lambda field if non-nil, zero value otherwise.

### GetLambdaOk

`func (o *AwsScanOptionsCreateAttributes) GetLambdaOk() (*bool, bool)`

GetLambdaOk returns a tuple with the Lambda field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLambda

`func (o *AwsScanOptionsCreateAttributes) SetLambda(v bool)`

SetLambda sets Lambda field to given value.


### GetSensitiveData

`func (o *AwsScanOptionsCreateAttributes) GetSensitiveData() bool`

GetSensitiveData returns the SensitiveData field if non-nil, zero value otherwise.

### GetSensitiveDataOk

`func (o *AwsScanOptionsCreateAttributes) GetSensitiveDataOk() (*bool, bool)`

GetSensitiveDataOk returns a tuple with the SensitiveData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSensitiveData

`func (o *AwsScanOptionsCreateAttributes) SetSensitiveData(v bool)`

SetSensitiveData sets SensitiveData field to given value.


### GetVulnContainersOs

`func (o *AwsScanOptionsCreateAttributes) GetVulnContainersOs() bool`

GetVulnContainersOs returns the VulnContainersOs field if non-nil, zero value otherwise.

### GetVulnContainersOsOk

`func (o *AwsScanOptionsCreateAttributes) GetVulnContainersOsOk() (*bool, bool)`

GetVulnContainersOsOk returns a tuple with the VulnContainersOs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVulnContainersOs

`func (o *AwsScanOptionsCreateAttributes) SetVulnContainersOs(v bool)`

SetVulnContainersOs sets VulnContainersOs field to given value.


### GetVulnHostOs

`func (o *AwsScanOptionsCreateAttributes) GetVulnHostOs() bool`

GetVulnHostOs returns the VulnHostOs field if non-nil, zero value otherwise.

### GetVulnHostOsOk

`func (o *AwsScanOptionsCreateAttributes) GetVulnHostOsOk() (*bool, bool)`

GetVulnHostOsOk returns a tuple with the VulnHostOs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVulnHostOs

`func (o *AwsScanOptionsCreateAttributes) SetVulnHostOs(v bool)`

SetVulnHostOs sets VulnHostOs field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


