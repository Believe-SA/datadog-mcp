# MicrosoftTeamsTenantBasedHandleInfoResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MicrosoftTeamsTenantBasedHandleInfoResponseAttributes**](MicrosoftTeamsTenantBasedHandleInfoResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the tenant-based handle. | [optional] 
**Type** | Pointer to [**MicrosoftTeamsTenantBasedHandleInfoType**](MicrosoftTeamsTenantBasedHandleInfoType.md) |  | [optional] [default to MS_TEAMS_TENANT_BASED_HANDLE_INFO]

## Methods

### NewMicrosoftTeamsTenantBasedHandleInfoResponseData

`func NewMicrosoftTeamsTenantBasedHandleInfoResponseData() *MicrosoftTeamsTenantBasedHandleInfoResponseData`

NewMicrosoftTeamsTenantBasedHandleInfoResponseData instantiates a new MicrosoftTeamsTenantBasedHandleInfoResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMicrosoftTeamsTenantBasedHandleInfoResponseDataWithDefaults

`func NewMicrosoftTeamsTenantBasedHandleInfoResponseDataWithDefaults() *MicrosoftTeamsTenantBasedHandleInfoResponseData`

NewMicrosoftTeamsTenantBasedHandleInfoResponseDataWithDefaults instantiates a new MicrosoftTeamsTenantBasedHandleInfoResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) GetAttributes() MicrosoftTeamsTenantBasedHandleInfoResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) GetAttributesOk() (*MicrosoftTeamsTenantBasedHandleInfoResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) SetAttributes(v MicrosoftTeamsTenantBasedHandleInfoResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) GetType() MicrosoftTeamsTenantBasedHandleInfoType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) GetTypeOk() (*MicrosoftTeamsTenantBasedHandleInfoType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) SetType(v MicrosoftTeamsTenantBasedHandleInfoType)`

SetType sets Type field to given value.

### HasType

`func (o *MicrosoftTeamsTenantBasedHandleInfoResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


