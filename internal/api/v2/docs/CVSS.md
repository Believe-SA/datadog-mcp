# CVSS

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Score** | **float64** | Vulnerability severity score. | 
**Severity** | [**VulnerabilitySeverity**](VulnerabilitySeverity.md) |  | 
**Vector** | **string** | Vulnerability CVSS vector. | 

## Methods

### NewCVSS

`func NewCVSS(score float64, severity VulnerabilitySeverity, vector string, ) *CVSS`

NewCVSS instantiates a new CVSS object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCVSSWithDefaults

`func NewCVSSWithDefaults() *CVSS`

NewCVSSWithDefaults instantiates a new CVSS object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScore

`func (o *CVSS) GetScore() float64`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *CVSS) GetScoreOk() (*float64, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *CVSS) SetScore(v float64)`

SetScore sets Score field to given value.


### GetSeverity

`func (o *CVSS) GetSeverity() VulnerabilitySeverity`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *CVSS) GetSeverityOk() (*VulnerabilitySeverity, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *CVSS) SetSeverity(v VulnerabilitySeverity)`

SetSeverity sets Severity field to given value.


### GetVector

`func (o *CVSS) GetVector() string`

GetVector returns the Vector field if non-nil, zero value otherwise.

### GetVectorOk

`func (o *CVSS) GetVectorOk() (*string, bool)`

GetVectorOk returns a tuple with the Vector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVector

`func (o *CVSS) SetVector(v string)`

SetVector sets Vector field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


