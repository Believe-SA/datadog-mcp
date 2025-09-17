# TeamLink

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**TeamLinkAttributes**](TeamLinkAttributes.md) |  | 
**Id** | **string** | The team link&#39;s identifier | 
**Type** | [**TeamLinkType**](TeamLinkType.md) |  | [default to TEAM_LINKS]

## Methods

### NewTeamLink

`func NewTeamLink(attributes TeamLinkAttributes, id string, type_ TeamLinkType, ) *TeamLink`

NewTeamLink instantiates a new TeamLink object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamLinkWithDefaults

`func NewTeamLinkWithDefaults() *TeamLink`

NewTeamLinkWithDefaults instantiates a new TeamLink object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TeamLink) GetAttributes() TeamLinkAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TeamLink) GetAttributesOk() (*TeamLinkAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TeamLink) SetAttributes(v TeamLinkAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *TeamLink) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TeamLink) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TeamLink) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *TeamLink) GetType() TeamLinkType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamLink) GetTypeOk() (*TeamLinkType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamLink) SetType(v TeamLinkType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


