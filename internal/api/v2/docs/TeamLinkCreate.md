# TeamLinkCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**TeamLinkAttributes**](TeamLinkAttributes.md) |  | 
**Type** | [**TeamLinkType**](TeamLinkType.md) |  | [default to TEAM_LINKS]

## Methods

### NewTeamLinkCreate

`func NewTeamLinkCreate(attributes TeamLinkAttributes, type_ TeamLinkType, ) *TeamLinkCreate`

NewTeamLinkCreate instantiates a new TeamLinkCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamLinkCreateWithDefaults

`func NewTeamLinkCreateWithDefaults() *TeamLinkCreate`

NewTeamLinkCreateWithDefaults instantiates a new TeamLinkCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TeamLinkCreate) GetAttributes() TeamLinkAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TeamLinkCreate) GetAttributesOk() (*TeamLinkAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TeamLinkCreate) SetAttributes(v TeamLinkAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *TeamLinkCreate) GetType() TeamLinkType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamLinkCreate) GetTypeOk() (*TeamLinkType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamLinkCreate) SetType(v TeamLinkType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


