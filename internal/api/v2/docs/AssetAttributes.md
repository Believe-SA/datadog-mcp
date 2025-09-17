# AssetAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Arch** | Pointer to **string** | Asset architecture. | [optional] 
**Environments** | **[]string** | List of environments where the asset is deployed. | 
**Name** | **string** | Asset name. | 
**OperatingSystem** | Pointer to [**AssetOperatingSystem**](AssetOperatingSystem.md) |  | [optional] 
**Risks** | [**AssetRisks**](AssetRisks.md) |  | 
**Teams** | Pointer to **[]string** | List of teams that own the asset. | [optional] 
**Type** | [**AssetType**](AssetType.md) |  | 
**Version** | Pointer to [**AssetVersion**](AssetVersion.md) |  | [optional] 

## Methods

### NewAssetAttributes

`func NewAssetAttributes(environments []string, name string, risks AssetRisks, type_ AssetType, ) *AssetAttributes`

NewAssetAttributes instantiates a new AssetAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAssetAttributesWithDefaults

`func NewAssetAttributesWithDefaults() *AssetAttributes`

NewAssetAttributesWithDefaults instantiates a new AssetAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArch

`func (o *AssetAttributes) GetArch() string`

GetArch returns the Arch field if non-nil, zero value otherwise.

### GetArchOk

`func (o *AssetAttributes) GetArchOk() (*string, bool)`

GetArchOk returns a tuple with the Arch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArch

`func (o *AssetAttributes) SetArch(v string)`

SetArch sets Arch field to given value.

### HasArch

`func (o *AssetAttributes) HasArch() bool`

HasArch returns a boolean if a field has been set.

### GetEnvironments

`func (o *AssetAttributes) GetEnvironments() []string`

GetEnvironments returns the Environments field if non-nil, zero value otherwise.

### GetEnvironmentsOk

`func (o *AssetAttributes) GetEnvironmentsOk() (*[]string, bool)`

GetEnvironmentsOk returns a tuple with the Environments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironments

`func (o *AssetAttributes) SetEnvironments(v []string)`

SetEnvironments sets Environments field to given value.


### GetName

`func (o *AssetAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AssetAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AssetAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetOperatingSystem

`func (o *AssetAttributes) GetOperatingSystem() AssetOperatingSystem`

GetOperatingSystem returns the OperatingSystem field if non-nil, zero value otherwise.

### GetOperatingSystemOk

`func (o *AssetAttributes) GetOperatingSystemOk() (*AssetOperatingSystem, bool)`

GetOperatingSystemOk returns a tuple with the OperatingSystem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperatingSystem

`func (o *AssetAttributes) SetOperatingSystem(v AssetOperatingSystem)`

SetOperatingSystem sets OperatingSystem field to given value.

### HasOperatingSystem

`func (o *AssetAttributes) HasOperatingSystem() bool`

HasOperatingSystem returns a boolean if a field has been set.

### GetRisks

`func (o *AssetAttributes) GetRisks() AssetRisks`

GetRisks returns the Risks field if non-nil, zero value otherwise.

### GetRisksOk

`func (o *AssetAttributes) GetRisksOk() (*AssetRisks, bool)`

GetRisksOk returns a tuple with the Risks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRisks

`func (o *AssetAttributes) SetRisks(v AssetRisks)`

SetRisks sets Risks field to given value.


### GetTeams

`func (o *AssetAttributes) GetTeams() []string`

GetTeams returns the Teams field if non-nil, zero value otherwise.

### GetTeamsOk

`func (o *AssetAttributes) GetTeamsOk() (*[]string, bool)`

GetTeamsOk returns a tuple with the Teams field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeams

`func (o *AssetAttributes) SetTeams(v []string)`

SetTeams sets Teams field to given value.

### HasTeams

`func (o *AssetAttributes) HasTeams() bool`

HasTeams returns a boolean if a field has been set.

### GetType

`func (o *AssetAttributes) GetType() AssetType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AssetAttributes) GetTypeOk() (*AssetType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AssetAttributes) SetType(v AssetType)`

SetType sets Type field to given value.


### GetVersion

`func (o *AssetAttributes) GetVersion() AssetVersion`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *AssetAttributes) GetVersionOk() (*AssetVersion, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *AssetAttributes) SetVersion(v AssetVersion)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *AssetAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


