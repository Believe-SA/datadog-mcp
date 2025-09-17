# ApplicationKeyResponseMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MaxAllowedPerUser** | Pointer to **int64** | Max allowed number of application keys per user. | [optional] 
**Page** | Pointer to [**ApplicationKeyResponseMetaPage**](ApplicationKeyResponseMetaPage.md) |  | [optional] 

## Methods

### NewApplicationKeyResponseMeta

`func NewApplicationKeyResponseMeta() *ApplicationKeyResponseMeta`

NewApplicationKeyResponseMeta instantiates a new ApplicationKeyResponseMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationKeyResponseMetaWithDefaults

`func NewApplicationKeyResponseMetaWithDefaults() *ApplicationKeyResponseMeta`

NewApplicationKeyResponseMetaWithDefaults instantiates a new ApplicationKeyResponseMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMaxAllowedPerUser

`func (o *ApplicationKeyResponseMeta) GetMaxAllowedPerUser() int64`

GetMaxAllowedPerUser returns the MaxAllowedPerUser field if non-nil, zero value otherwise.

### GetMaxAllowedPerUserOk

`func (o *ApplicationKeyResponseMeta) GetMaxAllowedPerUserOk() (*int64, bool)`

GetMaxAllowedPerUserOk returns a tuple with the MaxAllowedPerUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxAllowedPerUser

`func (o *ApplicationKeyResponseMeta) SetMaxAllowedPerUser(v int64)`

SetMaxAllowedPerUser sets MaxAllowedPerUser field to given value.

### HasMaxAllowedPerUser

`func (o *ApplicationKeyResponseMeta) HasMaxAllowedPerUser() bool`

HasMaxAllowedPerUser returns a boolean if a field has been set.

### GetPage

`func (o *ApplicationKeyResponseMeta) GetPage() ApplicationKeyResponseMetaPage`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *ApplicationKeyResponseMeta) GetPageOk() (*ApplicationKeyResponseMetaPage, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *ApplicationKeyResponseMeta) SetPage(v ApplicationKeyResponseMetaPage)`

SetPage sets Page field to given value.

### HasPage

`func (o *ApplicationKeyResponseMeta) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


