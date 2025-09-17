# FastlyAccountCreateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKey** | **string** | The API key for the Fastly account. | 
**Name** | **string** | The name of the Fastly account. | 
**Services** | Pointer to [**[]FastlyService**](FastlyService.md) | A list of services belonging to the parent account. | [optional] 

## Methods

### NewFastlyAccountCreateRequestAttributes

`func NewFastlyAccountCreateRequestAttributes(apiKey string, name string, ) *FastlyAccountCreateRequestAttributes`

NewFastlyAccountCreateRequestAttributes instantiates a new FastlyAccountCreateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFastlyAccountCreateRequestAttributesWithDefaults

`func NewFastlyAccountCreateRequestAttributesWithDefaults() *FastlyAccountCreateRequestAttributes`

NewFastlyAccountCreateRequestAttributesWithDefaults instantiates a new FastlyAccountCreateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKey

`func (o *FastlyAccountCreateRequestAttributes) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *FastlyAccountCreateRequestAttributes) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *FastlyAccountCreateRequestAttributes) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.


### GetName

`func (o *FastlyAccountCreateRequestAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *FastlyAccountCreateRequestAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *FastlyAccountCreateRequestAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetServices

`func (o *FastlyAccountCreateRequestAttributes) GetServices() []FastlyService`

GetServices returns the Services field if non-nil, zero value otherwise.

### GetServicesOk

`func (o *FastlyAccountCreateRequestAttributes) GetServicesOk() (*[]FastlyService, bool)`

GetServicesOk returns a tuple with the Services field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServices

`func (o *FastlyAccountCreateRequestAttributes) SetServices(v []FastlyService)`

SetServices sets Services field to given value.

### HasServices

`func (o *FastlyAccountCreateRequestAttributes) HasServices() bool`

HasServices returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


