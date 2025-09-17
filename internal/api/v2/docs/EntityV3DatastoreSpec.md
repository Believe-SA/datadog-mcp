# EntityV3DatastoreSpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ComponentOf** | Pointer to **[]string** | A list of components the datastore is a part of | [optional] 
**Lifecycle** | Pointer to **string** | The lifecycle state of the datastore. | [optional] 
**Tier** | Pointer to **string** | The importance of the datastore. | [optional] 
**Type** | Pointer to **string** | The type of datastore. | [optional] 

## Methods

### NewEntityV3DatastoreSpec

`func NewEntityV3DatastoreSpec() *EntityV3DatastoreSpec`

NewEntityV3DatastoreSpec instantiates a new EntityV3DatastoreSpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3DatastoreSpecWithDefaults

`func NewEntityV3DatastoreSpecWithDefaults() *EntityV3DatastoreSpec`

NewEntityV3DatastoreSpecWithDefaults instantiates a new EntityV3DatastoreSpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetComponentOf

`func (o *EntityV3DatastoreSpec) GetComponentOf() []string`

GetComponentOf returns the ComponentOf field if non-nil, zero value otherwise.

### GetComponentOfOk

`func (o *EntityV3DatastoreSpec) GetComponentOfOk() (*[]string, bool)`

GetComponentOfOk returns a tuple with the ComponentOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponentOf

`func (o *EntityV3DatastoreSpec) SetComponentOf(v []string)`

SetComponentOf sets ComponentOf field to given value.

### HasComponentOf

`func (o *EntityV3DatastoreSpec) HasComponentOf() bool`

HasComponentOf returns a boolean if a field has been set.

### GetLifecycle

`func (o *EntityV3DatastoreSpec) GetLifecycle() string`

GetLifecycle returns the Lifecycle field if non-nil, zero value otherwise.

### GetLifecycleOk

`func (o *EntityV3DatastoreSpec) GetLifecycleOk() (*string, bool)`

GetLifecycleOk returns a tuple with the Lifecycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycle

`func (o *EntityV3DatastoreSpec) SetLifecycle(v string)`

SetLifecycle sets Lifecycle field to given value.

### HasLifecycle

`func (o *EntityV3DatastoreSpec) HasLifecycle() bool`

HasLifecycle returns a boolean if a field has been set.

### GetTier

`func (o *EntityV3DatastoreSpec) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *EntityV3DatastoreSpec) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *EntityV3DatastoreSpec) SetTier(v string)`

SetTier sets Tier field to given value.

### HasTier

`func (o *EntityV3DatastoreSpec) HasTier() bool`

HasTier returns a boolean if a field has been set.

### GetType

`func (o *EntityV3DatastoreSpec) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EntityV3DatastoreSpec) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EntityV3DatastoreSpec) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *EntityV3DatastoreSpec) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


