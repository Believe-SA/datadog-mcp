# EntityV3DatadogCodeLocationItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Paths** | Pointer to **[]string** | The paths (glob) to the source code of the service. | [optional] 
**RepositoryURL** | Pointer to **string** | The repository path of the source code of the entity. | [optional] 

## Methods

### NewEntityV3DatadogCodeLocationItem

`func NewEntityV3DatadogCodeLocationItem() *EntityV3DatadogCodeLocationItem`

NewEntityV3DatadogCodeLocationItem instantiates a new EntityV3DatadogCodeLocationItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3DatadogCodeLocationItemWithDefaults

`func NewEntityV3DatadogCodeLocationItemWithDefaults() *EntityV3DatadogCodeLocationItem`

NewEntityV3DatadogCodeLocationItemWithDefaults instantiates a new EntityV3DatadogCodeLocationItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPaths

`func (o *EntityV3DatadogCodeLocationItem) GetPaths() []string`

GetPaths returns the Paths field if non-nil, zero value otherwise.

### GetPathsOk

`func (o *EntityV3DatadogCodeLocationItem) GetPathsOk() (*[]string, bool)`

GetPathsOk returns a tuple with the Paths field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaths

`func (o *EntityV3DatadogCodeLocationItem) SetPaths(v []string)`

SetPaths sets Paths field to given value.

### HasPaths

`func (o *EntityV3DatadogCodeLocationItem) HasPaths() bool`

HasPaths returns a boolean if a field has been set.

### GetRepositoryURL

`func (o *EntityV3DatadogCodeLocationItem) GetRepositoryURL() string`

GetRepositoryURL returns the RepositoryURL field if non-nil, zero value otherwise.

### GetRepositoryURLOk

`func (o *EntityV3DatadogCodeLocationItem) GetRepositoryURLOk() (*string, bool)`

GetRepositoryURLOk returns a tuple with the RepositoryURL field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepositoryURL

`func (o *EntityV3DatadogCodeLocationItem) SetRepositoryURL(v string)`

SetRepositoryURL sets RepositoryURL field to given value.

### HasRepositoryURL

`func (o *EntityV3DatadogCodeLocationItem) HasRepositoryURL() bool`

HasRepositoryURL returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


