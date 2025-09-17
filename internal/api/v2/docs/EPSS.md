# EPSS

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Score** | **float64** | Vulnerability EPSS severity score. | 
**Severity** | [**VulnerabilitySeverity**](VulnerabilitySeverity.md) |  | 

## Methods

### NewEPSS

`func NewEPSS(score float64, severity VulnerabilitySeverity, ) *EPSS`

NewEPSS instantiates a new EPSS object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEPSSWithDefaults

`func NewEPSSWithDefaults() *EPSS`

NewEPSSWithDefaults instantiates a new EPSS object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScore

`func (o *EPSS) GetScore() float64`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *EPSS) GetScoreOk() (*float64, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *EPSS) SetScore(v float64)`

SetScore sets Score field to given value.


### GetSeverity

`func (o *EPSS) GetSeverity() VulnerabilitySeverity`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *EPSS) GetSeverityOk() (*VulnerabilitySeverity, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *EPSS) SetSeverity(v VulnerabilitySeverity)`

SetSeverity sets Severity field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


