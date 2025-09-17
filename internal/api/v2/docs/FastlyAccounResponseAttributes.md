# FastlyAccounResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The name of the Fastly account. | 
**Services** | Pointer to [**[]FastlyService**](FastlyService.md) | A list of services belonging to the parent account. | [optional] 

## Methods

### NewFastlyAccounResponseAttributes

`func NewFastlyAccounResponseAttributes(name string, ) *FastlyAccounResponseAttributes`

NewFastlyAccounResponseAttributes instantiates a new FastlyAccounResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFastlyAccounResponseAttributesWithDefaults

`func NewFastlyAccounResponseAttributesWithDefaults() *FastlyAccounResponseAttributes`

NewFastlyAccounResponseAttributesWithDefaults instantiates a new FastlyAccounResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *FastlyAccounResponseAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *FastlyAccounResponseAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *FastlyAccounResponseAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetServices

`func (o *FastlyAccounResponseAttributes) GetServices() []FastlyService`

GetServices returns the Services field if non-nil, zero value otherwise.

### GetServicesOk

`func (o *FastlyAccounResponseAttributes) GetServicesOk() (*[]FastlyService, bool)`

GetServicesOk returns a tuple with the Services field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServices

`func (o *FastlyAccounResponseAttributes) SetServices(v []FastlyService)`

SetServices sets Services field to given value.

### HasServices

`func (o *FastlyAccounResponseAttributes) HasServices() bool`

HasServices returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


