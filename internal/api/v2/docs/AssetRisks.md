# AssetRisks

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HasAccessToSensitiveData** | Pointer to **bool** | Whether the asset has access to sensitive data or not. | [optional] 
**HasPrivilegedAccess** | Pointer to **bool** | Whether the asset has privileged access or not. | [optional] 
**InProduction** | **bool** | Whether the asset is in production or not. | 
**IsPubliclyAccessible** | Pointer to **bool** | Whether the asset is publicly accessible or not. | [optional] 
**UnderAttack** | Pointer to **bool** | Whether the asset is under attack or not. | [optional] 

## Methods

### NewAssetRisks

`func NewAssetRisks(inProduction bool, ) *AssetRisks`

NewAssetRisks instantiates a new AssetRisks object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAssetRisksWithDefaults

`func NewAssetRisksWithDefaults() *AssetRisks`

NewAssetRisksWithDefaults instantiates a new AssetRisks object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHasAccessToSensitiveData

`func (o *AssetRisks) GetHasAccessToSensitiveData() bool`

GetHasAccessToSensitiveData returns the HasAccessToSensitiveData field if non-nil, zero value otherwise.

### GetHasAccessToSensitiveDataOk

`func (o *AssetRisks) GetHasAccessToSensitiveDataOk() (*bool, bool)`

GetHasAccessToSensitiveDataOk returns a tuple with the HasAccessToSensitiveData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasAccessToSensitiveData

`func (o *AssetRisks) SetHasAccessToSensitiveData(v bool)`

SetHasAccessToSensitiveData sets HasAccessToSensitiveData field to given value.

### HasHasAccessToSensitiveData

`func (o *AssetRisks) HasHasAccessToSensitiveData() bool`

HasHasAccessToSensitiveData returns a boolean if a field has been set.

### GetHasPrivilegedAccess

`func (o *AssetRisks) GetHasPrivilegedAccess() bool`

GetHasPrivilegedAccess returns the HasPrivilegedAccess field if non-nil, zero value otherwise.

### GetHasPrivilegedAccessOk

`func (o *AssetRisks) GetHasPrivilegedAccessOk() (*bool, bool)`

GetHasPrivilegedAccessOk returns a tuple with the HasPrivilegedAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPrivilegedAccess

`func (o *AssetRisks) SetHasPrivilegedAccess(v bool)`

SetHasPrivilegedAccess sets HasPrivilegedAccess field to given value.

### HasHasPrivilegedAccess

`func (o *AssetRisks) HasHasPrivilegedAccess() bool`

HasHasPrivilegedAccess returns a boolean if a field has been set.

### GetInProduction

`func (o *AssetRisks) GetInProduction() bool`

GetInProduction returns the InProduction field if non-nil, zero value otherwise.

### GetInProductionOk

`func (o *AssetRisks) GetInProductionOk() (*bool, bool)`

GetInProductionOk returns a tuple with the InProduction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInProduction

`func (o *AssetRisks) SetInProduction(v bool)`

SetInProduction sets InProduction field to given value.


### GetIsPubliclyAccessible

`func (o *AssetRisks) GetIsPubliclyAccessible() bool`

GetIsPubliclyAccessible returns the IsPubliclyAccessible field if non-nil, zero value otherwise.

### GetIsPubliclyAccessibleOk

`func (o *AssetRisks) GetIsPubliclyAccessibleOk() (*bool, bool)`

GetIsPubliclyAccessibleOk returns a tuple with the IsPubliclyAccessible field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPubliclyAccessible

`func (o *AssetRisks) SetIsPubliclyAccessible(v bool)`

SetIsPubliclyAccessible sets IsPubliclyAccessible field to given value.

### HasIsPubliclyAccessible

`func (o *AssetRisks) HasIsPubliclyAccessible() bool`

HasIsPubliclyAccessible returns a boolean if a field has been set.

### GetUnderAttack

`func (o *AssetRisks) GetUnderAttack() bool`

GetUnderAttack returns the UnderAttack field if non-nil, zero value otherwise.

### GetUnderAttackOk

`func (o *AssetRisks) GetUnderAttackOk() (*bool, bool)`

GetUnderAttackOk returns a tuple with the UnderAttack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnderAttack

`func (o *AssetRisks) SetUnderAttack(v bool)`

SetUnderAttack sets UnderAttack field to given value.

### HasUnderAttack

`func (o *AssetRisks) HasUnderAttack() bool`

HasUnderAttack returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


