# Remediation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoSolvable** | **bool** | Whether the vulnerability can be resolved when recompiling the package or not. | 
**AvoidedAdvisories** | [**[]Advisory**](Advisory.md) | Avoided advisories. | 
**FixedAdvisories** | [**[]Advisory**](Advisory.md) | Remediation fixed advisories. | 
**LibraryName** | **string** | Library name remediating the vulnerability. | 
**LibraryVersion** | **string** | Library version remediating the vulnerability. | 
**NewAdvisories** | [**[]Advisory**](Advisory.md) | New advisories. | 
**RemainingAdvisories** | [**[]Advisory**](Advisory.md) | Remaining advisories. | 
**Type** | **string** | Remediation type. | 

## Methods

### NewRemediation

`func NewRemediation(autoSolvable bool, avoidedAdvisories []Advisory, fixedAdvisories []Advisory, libraryName string, libraryVersion string, newAdvisories []Advisory, remainingAdvisories []Advisory, type_ string, ) *Remediation`

NewRemediation instantiates a new Remediation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRemediationWithDefaults

`func NewRemediationWithDefaults() *Remediation`

NewRemediationWithDefaults instantiates a new Remediation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoSolvable

`func (o *Remediation) GetAutoSolvable() bool`

GetAutoSolvable returns the AutoSolvable field if non-nil, zero value otherwise.

### GetAutoSolvableOk

`func (o *Remediation) GetAutoSolvableOk() (*bool, bool)`

GetAutoSolvableOk returns a tuple with the AutoSolvable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoSolvable

`func (o *Remediation) SetAutoSolvable(v bool)`

SetAutoSolvable sets AutoSolvable field to given value.


### GetAvoidedAdvisories

`func (o *Remediation) GetAvoidedAdvisories() []Advisory`

GetAvoidedAdvisories returns the AvoidedAdvisories field if non-nil, zero value otherwise.

### GetAvoidedAdvisoriesOk

`func (o *Remediation) GetAvoidedAdvisoriesOk() (*[]Advisory, bool)`

GetAvoidedAdvisoriesOk returns a tuple with the AvoidedAdvisories field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvoidedAdvisories

`func (o *Remediation) SetAvoidedAdvisories(v []Advisory)`

SetAvoidedAdvisories sets AvoidedAdvisories field to given value.


### GetFixedAdvisories

`func (o *Remediation) GetFixedAdvisories() []Advisory`

GetFixedAdvisories returns the FixedAdvisories field if non-nil, zero value otherwise.

### GetFixedAdvisoriesOk

`func (o *Remediation) GetFixedAdvisoriesOk() (*[]Advisory, bool)`

GetFixedAdvisoriesOk returns a tuple with the FixedAdvisories field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedAdvisories

`func (o *Remediation) SetFixedAdvisories(v []Advisory)`

SetFixedAdvisories sets FixedAdvisories field to given value.


### GetLibraryName

`func (o *Remediation) GetLibraryName() string`

GetLibraryName returns the LibraryName field if non-nil, zero value otherwise.

### GetLibraryNameOk

`func (o *Remediation) GetLibraryNameOk() (*string, bool)`

GetLibraryNameOk returns a tuple with the LibraryName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibraryName

`func (o *Remediation) SetLibraryName(v string)`

SetLibraryName sets LibraryName field to given value.


### GetLibraryVersion

`func (o *Remediation) GetLibraryVersion() string`

GetLibraryVersion returns the LibraryVersion field if non-nil, zero value otherwise.

### GetLibraryVersionOk

`func (o *Remediation) GetLibraryVersionOk() (*string, bool)`

GetLibraryVersionOk returns a tuple with the LibraryVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLibraryVersion

`func (o *Remediation) SetLibraryVersion(v string)`

SetLibraryVersion sets LibraryVersion field to given value.


### GetNewAdvisories

`func (o *Remediation) GetNewAdvisories() []Advisory`

GetNewAdvisories returns the NewAdvisories field if non-nil, zero value otherwise.

### GetNewAdvisoriesOk

`func (o *Remediation) GetNewAdvisoriesOk() (*[]Advisory, bool)`

GetNewAdvisoriesOk returns a tuple with the NewAdvisories field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewAdvisories

`func (o *Remediation) SetNewAdvisories(v []Advisory)`

SetNewAdvisories sets NewAdvisories field to given value.


### GetRemainingAdvisories

`func (o *Remediation) GetRemainingAdvisories() []Advisory`

GetRemainingAdvisories returns the RemainingAdvisories field if non-nil, zero value otherwise.

### GetRemainingAdvisoriesOk

`func (o *Remediation) GetRemainingAdvisoriesOk() (*[]Advisory, bool)`

GetRemainingAdvisoriesOk returns a tuple with the RemainingAdvisories field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemainingAdvisories

`func (o *Remediation) SetRemainingAdvisories(v []Advisory)`

SetRemainingAdvisories sets RemainingAdvisories field to given value.


### GetType

`func (o *Remediation) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Remediation) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Remediation) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


