# EntityV3ServiceSpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ComponentOf** | Pointer to **[]string** | A list of components the service is a part of | [optional] 
**DependsOn** | Pointer to **[]string** | A list of components the service depends on. | [optional] 
**Languages** | Pointer to **[]string** | The service&#39;s programming language. | [optional] 
**Lifecycle** | Pointer to **string** | The lifecycle state of the component. | [optional] 
**Tier** | Pointer to **string** | The importance of the component. | [optional] 
**Type** | Pointer to **string** | The type of service. | [optional] 

## Methods

### NewEntityV3ServiceSpec

`func NewEntityV3ServiceSpec() *EntityV3ServiceSpec`

NewEntityV3ServiceSpec instantiates a new EntityV3ServiceSpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3ServiceSpecWithDefaults

`func NewEntityV3ServiceSpecWithDefaults() *EntityV3ServiceSpec`

NewEntityV3ServiceSpecWithDefaults instantiates a new EntityV3ServiceSpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetComponentOf

`func (o *EntityV3ServiceSpec) GetComponentOf() []string`

GetComponentOf returns the ComponentOf field if non-nil, zero value otherwise.

### GetComponentOfOk

`func (o *EntityV3ServiceSpec) GetComponentOfOk() (*[]string, bool)`

GetComponentOfOk returns a tuple with the ComponentOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponentOf

`func (o *EntityV3ServiceSpec) SetComponentOf(v []string)`

SetComponentOf sets ComponentOf field to given value.

### HasComponentOf

`func (o *EntityV3ServiceSpec) HasComponentOf() bool`

HasComponentOf returns a boolean if a field has been set.

### GetDependsOn

`func (o *EntityV3ServiceSpec) GetDependsOn() []string`

GetDependsOn returns the DependsOn field if non-nil, zero value otherwise.

### GetDependsOnOk

`func (o *EntityV3ServiceSpec) GetDependsOnOk() (*[]string, bool)`

GetDependsOnOk returns a tuple with the DependsOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDependsOn

`func (o *EntityV3ServiceSpec) SetDependsOn(v []string)`

SetDependsOn sets DependsOn field to given value.

### HasDependsOn

`func (o *EntityV3ServiceSpec) HasDependsOn() bool`

HasDependsOn returns a boolean if a field has been set.

### GetLanguages

`func (o *EntityV3ServiceSpec) GetLanguages() []string`

GetLanguages returns the Languages field if non-nil, zero value otherwise.

### GetLanguagesOk

`func (o *EntityV3ServiceSpec) GetLanguagesOk() (*[]string, bool)`

GetLanguagesOk returns a tuple with the Languages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguages

`func (o *EntityV3ServiceSpec) SetLanguages(v []string)`

SetLanguages sets Languages field to given value.

### HasLanguages

`func (o *EntityV3ServiceSpec) HasLanguages() bool`

HasLanguages returns a boolean if a field has been set.

### GetLifecycle

`func (o *EntityV3ServiceSpec) GetLifecycle() string`

GetLifecycle returns the Lifecycle field if non-nil, zero value otherwise.

### GetLifecycleOk

`func (o *EntityV3ServiceSpec) GetLifecycleOk() (*string, bool)`

GetLifecycleOk returns a tuple with the Lifecycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycle

`func (o *EntityV3ServiceSpec) SetLifecycle(v string)`

SetLifecycle sets Lifecycle field to given value.

### HasLifecycle

`func (o *EntityV3ServiceSpec) HasLifecycle() bool`

HasLifecycle returns a boolean if a field has been set.

### GetTier

`func (o *EntityV3ServiceSpec) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *EntityV3ServiceSpec) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *EntityV3ServiceSpec) SetTier(v string)`

SetTier sets Tier field to given value.

### HasTier

`func (o *EntityV3ServiceSpec) HasTier() bool`

HasTier returns a boolean if a field has been set.

### GetType

`func (o *EntityV3ServiceSpec) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EntityV3ServiceSpec) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EntityV3ServiceSpec) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *EntityV3ServiceSpec) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


