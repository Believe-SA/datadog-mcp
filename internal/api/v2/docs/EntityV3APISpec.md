# EntityV3APISpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ImplementedBy** | Pointer to **[]string** | Services which implemented the API. | [optional] 
**Interface** | Pointer to [**EntityV3APISpecInterface**](EntityV3APISpecInterface.md) |  | [optional] 
**Lifecycle** | Pointer to **string** | The lifecycle state of the component. | [optional] 
**Tier** | Pointer to **string** | The importance of the component. | [optional] 
**Type** | Pointer to **string** | The type of API. | [optional] 

## Methods

### NewEntityV3APISpec

`func NewEntityV3APISpec() *EntityV3APISpec`

NewEntityV3APISpec instantiates a new EntityV3APISpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3APISpecWithDefaults

`func NewEntityV3APISpecWithDefaults() *EntityV3APISpec`

NewEntityV3APISpecWithDefaults instantiates a new EntityV3APISpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetImplementedBy

`func (o *EntityV3APISpec) GetImplementedBy() []string`

GetImplementedBy returns the ImplementedBy field if non-nil, zero value otherwise.

### GetImplementedByOk

`func (o *EntityV3APISpec) GetImplementedByOk() (*[]string, bool)`

GetImplementedByOk returns a tuple with the ImplementedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImplementedBy

`func (o *EntityV3APISpec) SetImplementedBy(v []string)`

SetImplementedBy sets ImplementedBy field to given value.

### HasImplementedBy

`func (o *EntityV3APISpec) HasImplementedBy() bool`

HasImplementedBy returns a boolean if a field has been set.

### GetInterface

`func (o *EntityV3APISpec) GetInterface() EntityV3APISpecInterface`

GetInterface returns the Interface field if non-nil, zero value otherwise.

### GetInterfaceOk

`func (o *EntityV3APISpec) GetInterfaceOk() (*EntityV3APISpecInterface, bool)`

GetInterfaceOk returns a tuple with the Interface field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterface

`func (o *EntityV3APISpec) SetInterface(v EntityV3APISpecInterface)`

SetInterface sets Interface field to given value.

### HasInterface

`func (o *EntityV3APISpec) HasInterface() bool`

HasInterface returns a boolean if a field has been set.

### GetLifecycle

`func (o *EntityV3APISpec) GetLifecycle() string`

GetLifecycle returns the Lifecycle field if non-nil, zero value otherwise.

### GetLifecycleOk

`func (o *EntityV3APISpec) GetLifecycleOk() (*string, bool)`

GetLifecycleOk returns a tuple with the Lifecycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycle

`func (o *EntityV3APISpec) SetLifecycle(v string)`

SetLifecycle sets Lifecycle field to given value.

### HasLifecycle

`func (o *EntityV3APISpec) HasLifecycle() bool`

HasLifecycle returns a boolean if a field has been set.

### GetTier

`func (o *EntityV3APISpec) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *EntityV3APISpec) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *EntityV3APISpec) SetTier(v string)`

SetTier sets Tier field to given value.

### HasTier

`func (o *EntityV3APISpec) HasTier() bool`

HasTier returns a boolean if a field has been set.

### GetType

`func (o *EntityV3APISpec) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EntityV3APISpec) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EntityV3APISpec) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *EntityV3APISpec) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


