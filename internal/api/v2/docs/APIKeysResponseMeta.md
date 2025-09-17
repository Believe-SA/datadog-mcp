# APIKeysResponseMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MaxAllowed** | Pointer to **int64** | Max allowed number of API keys. | [optional] 
**Page** | Pointer to [**APIKeysResponseMetaPage**](APIKeysResponseMetaPage.md) |  | [optional] 

## Methods

### NewAPIKeysResponseMeta

`func NewAPIKeysResponseMeta() *APIKeysResponseMeta`

NewAPIKeysResponseMeta instantiates a new APIKeysResponseMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAPIKeysResponseMetaWithDefaults

`func NewAPIKeysResponseMetaWithDefaults() *APIKeysResponseMeta`

NewAPIKeysResponseMetaWithDefaults instantiates a new APIKeysResponseMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMaxAllowed

`func (o *APIKeysResponseMeta) GetMaxAllowed() int64`

GetMaxAllowed returns the MaxAllowed field if non-nil, zero value otherwise.

### GetMaxAllowedOk

`func (o *APIKeysResponseMeta) GetMaxAllowedOk() (*int64, bool)`

GetMaxAllowedOk returns a tuple with the MaxAllowed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAllowed

`func (o *APIKeysResponseMeta) SetMaxAllowed(v int64)`

SetMaxAllowed sets MaxAllowed field to given value.

### HasMaxAllowed

`func (o *APIKeysResponseMeta) HasMaxAllowed() bool`

HasMaxAllowed returns a boolean if a field has been set.

### GetPage

`func (o *APIKeysResponseMeta) GetPage() APIKeysResponseMetaPage`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *APIKeysResponseMeta) GetPageOk() (*APIKeysResponseMetaPage, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *APIKeysResponseMeta) SetPage(v APIKeysResponseMetaPage)`

SetPage sets Page field to given value.

### HasPage

`func (o *APIKeysResponseMeta) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


