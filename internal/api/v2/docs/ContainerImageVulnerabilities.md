# ContainerImageVulnerabilities

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssetId** | Pointer to **string** | ID of the Container Image. | [optional] 
**Critical** | Pointer to **int64** | Number of vulnerabilities with CVSS Critical severity. | [optional] 
**High** | Pointer to **int64** | Number of vulnerabilities with CVSS High severity. | [optional] 
**Low** | Pointer to **int64** | Number of vulnerabilities with CVSS Low severity. | [optional] 
**Medium** | Pointer to **int64** | Number of vulnerabilities with CVSS Medium severity. | [optional] 
**None** | Pointer to **int64** | Number of vulnerabilities with CVSS None severity. | [optional] 
**Unknown** | Pointer to **int64** | Number of vulnerabilities with an unknown CVSS severity. | [optional] 

## Methods

### NewContainerImageVulnerabilities

`func NewContainerImageVulnerabilities() *ContainerImageVulnerabilities`

NewContainerImageVulnerabilities instantiates a new ContainerImageVulnerabilities object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerImageVulnerabilitiesWithDefaults

`func NewContainerImageVulnerabilitiesWithDefaults() *ContainerImageVulnerabilities`

NewContainerImageVulnerabilitiesWithDefaults instantiates a new ContainerImageVulnerabilities object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssetId

`func (o *ContainerImageVulnerabilities) GetAssetId() string`

GetAssetId returns the AssetId field if non-nil, zero value otherwise.

### GetAssetIdOk

`func (o *ContainerImageVulnerabilities) GetAssetIdOk() (*string, bool)`

GetAssetIdOk returns a tuple with the AssetId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssetId

`func (o *ContainerImageVulnerabilities) SetAssetId(v string)`

SetAssetId sets AssetId field to given value.

### HasAssetId

`func (o *ContainerImageVulnerabilities) HasAssetId() bool`

HasAssetId returns a boolean if a field has been set.

### GetCritical

`func (o *ContainerImageVulnerabilities) GetCritical() int64`

GetCritical returns the Critical field if non-nil, zero value otherwise.

### GetCriticalOk

`func (o *ContainerImageVulnerabilities) GetCriticalOk() (*int64, bool)`

GetCriticalOk returns a tuple with the Critical field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCritical

`func (o *ContainerImageVulnerabilities) SetCritical(v int64)`

SetCritical sets Critical field to given value.

### HasCritical

`func (o *ContainerImageVulnerabilities) HasCritical() bool`

HasCritical returns a boolean if a field has been set.

### GetHigh

`func (o *ContainerImageVulnerabilities) GetHigh() int64`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *ContainerImageVulnerabilities) GetHighOk() (*int64, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *ContainerImageVulnerabilities) SetHigh(v int64)`

SetHigh sets High field to given value.

### HasHigh

`func (o *ContainerImageVulnerabilities) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *ContainerImageVulnerabilities) GetLow() int64`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *ContainerImageVulnerabilities) GetLowOk() (*int64, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *ContainerImageVulnerabilities) SetLow(v int64)`

SetLow sets Low field to given value.

### HasLow

`func (o *ContainerImageVulnerabilities) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetMedium

`func (o *ContainerImageVulnerabilities) GetMedium() int64`

GetMedium returns the Medium field if non-nil, zero value otherwise.

### GetMediumOk

`func (o *ContainerImageVulnerabilities) GetMediumOk() (*int64, bool)`

GetMediumOk returns a tuple with the Medium field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedium

`func (o *ContainerImageVulnerabilities) SetMedium(v int64)`

SetMedium sets Medium field to given value.

### HasMedium

`func (o *ContainerImageVulnerabilities) HasMedium() bool`

HasMedium returns a boolean if a field has been set.

### GetNone

`func (o *ContainerImageVulnerabilities) GetNone() int64`

GetNone returns the None field if non-nil, zero value otherwise.

### GetNoneOk

`func (o *ContainerImageVulnerabilities) GetNoneOk() (*int64, bool)`

GetNoneOk returns a tuple with the None field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNone

`func (o *ContainerImageVulnerabilities) SetNone(v int64)`

SetNone sets None field to given value.

### HasNone

`func (o *ContainerImageVulnerabilities) HasNone() bool`

HasNone returns a boolean if a field has been set.

### GetUnknown

`func (o *ContainerImageVulnerabilities) GetUnknown() int64`

GetUnknown returns the Unknown field if non-nil, zero value otherwise.

### GetUnknownOk

`func (o *ContainerImageVulnerabilities) GetUnknownOk() (*int64, bool)`

GetUnknownOk returns a tuple with the Unknown field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnknown

`func (o *ContainerImageVulnerabilities) SetUnknown(v int64)`

SetUnknown sets Unknown field to given value.

### HasUnknown

`func (o *ContainerImageVulnerabilities) HasUnknown() bool`

HasUnknown returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


