# Library

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Vulnerability library name. | 
**Version** | Pointer to **string** | Vulnerability library version. | [optional] 

## Methods

### NewLibrary

`func NewLibrary(name string, ) *Library`

NewLibrary instantiates a new Library object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLibraryWithDefaults

`func NewLibraryWithDefaults() *Library`

NewLibraryWithDefaults instantiates a new Library object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *Library) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Library) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Library) SetName(v string)`

SetName sets Name field to given value.


### GetVersion

`func (o *Library) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *Library) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *Library) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *Library) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


