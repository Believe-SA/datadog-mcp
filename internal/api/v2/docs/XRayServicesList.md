# XRayServicesList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IncludeAll** | **bool** | Include all services. | 
**IncludeOnly** | **[]string** | Include only these services. | 

## Methods

### NewXRayServicesList

`func NewXRayServicesList(includeAll bool, includeOnly []string, ) *XRayServicesList`

NewXRayServicesList instantiates a new XRayServicesList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewXRayServicesListWithDefaults

`func NewXRayServicesListWithDefaults() *XRayServicesList`

NewXRayServicesListWithDefaults instantiates a new XRayServicesList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIncludeAll

`func (o *XRayServicesList) GetIncludeAll() bool`

GetIncludeAll returns the IncludeAll field if non-nil, zero value otherwise.

### GetIncludeAllOk

`func (o *XRayServicesList) GetIncludeAllOk() (*bool, bool)`

GetIncludeAllOk returns a tuple with the IncludeAll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeAll

`func (o *XRayServicesList) SetIncludeAll(v bool)`

SetIncludeAll sets IncludeAll field to given value.


### GetIncludeOnly

`func (o *XRayServicesList) GetIncludeOnly() []string`

GetIncludeOnly returns the IncludeOnly field if non-nil, zero value otherwise.

### GetIncludeOnlyOk

`func (o *XRayServicesList) GetIncludeOnlyOk() (*[]string, bool)`

GetIncludeOnlyOk returns a tuple with the IncludeOnly field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeOnly

`func (o *XRayServicesList) SetIncludeOnly(v []string)`

SetIncludeOnly sets IncludeOnly field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


