# FastlyService

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The ID of the Fastly service | 
**Tags** | Pointer to **[]string** | A list of tags for the Fastly service. | [optional] 

## Methods

### NewFastlyService

`func NewFastlyService(id string, ) *FastlyService`

NewFastlyService instantiates a new FastlyService object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFastlyServiceWithDefaults

`func NewFastlyServiceWithDefaults() *FastlyService`

NewFastlyServiceWithDefaults instantiates a new FastlyService object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *FastlyService) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *FastlyService) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *FastlyService) SetId(v string)`

SetId sets Id field to given value.


### GetTags

`func (o *FastlyService) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *FastlyService) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *FastlyService) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *FastlyService) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


