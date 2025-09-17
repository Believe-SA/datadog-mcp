# EntityV3SystemSpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Components** | Pointer to **[]string** | A list of components belongs to the system. | [optional] 
**Lifecycle** | Pointer to **string** | The lifecycle state of the component. | [optional] 
**Tier** | Pointer to **string** | An entity reference to the owner of the component. | [optional] 

## Methods

### NewEntityV3SystemSpec

`func NewEntityV3SystemSpec() *EntityV3SystemSpec`

NewEntityV3SystemSpec instantiates a new EntityV3SystemSpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3SystemSpecWithDefaults

`func NewEntityV3SystemSpecWithDefaults() *EntityV3SystemSpec`

NewEntityV3SystemSpecWithDefaults instantiates a new EntityV3SystemSpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetComponents

`func (o *EntityV3SystemSpec) GetComponents() []string`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *EntityV3SystemSpec) GetComponentsOk() (*[]string, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *EntityV3SystemSpec) SetComponents(v []string)`

SetComponents sets Components field to given value.

### HasComponents

`func (o *EntityV3SystemSpec) HasComponents() bool`

HasComponents returns a boolean if a field has been set.

### GetLifecycle

`func (o *EntityV3SystemSpec) GetLifecycle() string`

GetLifecycle returns the Lifecycle field if non-nil, zero value otherwise.

### GetLifecycleOk

`func (o *EntityV3SystemSpec) GetLifecycleOk() (*string, bool)`

GetLifecycleOk returns a tuple with the Lifecycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycle

`func (o *EntityV3SystemSpec) SetLifecycle(v string)`

SetLifecycle sets Lifecycle field to given value.

### HasLifecycle

`func (o *EntityV3SystemSpec) HasLifecycle() bool`

HasLifecycle returns a boolean if a field has been set.

### GetTier

`func (o *EntityV3SystemSpec) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *EntityV3SystemSpec) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *EntityV3SystemSpec) SetTier(v string)`

SetTier sets Tier field to given value.

### HasTier

`func (o *EntityV3SystemSpec) HasTier() bool`

HasTier returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


