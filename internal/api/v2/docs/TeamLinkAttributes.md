# TeamLinkAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Label** | **string** | The link&#39;s label | 
**Position** | Pointer to **int32** | The link&#39;s position, used to sort links for the team | [optional] 
**TeamId** | Pointer to **string** | ID of the team the link is associated with | [optional] [readonly] 
**Url** | **string** | The URL for the link | 

## Methods

### NewTeamLinkAttributes

`func NewTeamLinkAttributes(label string, url string, ) *TeamLinkAttributes`

NewTeamLinkAttributes instantiates a new TeamLinkAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamLinkAttributesWithDefaults

`func NewTeamLinkAttributesWithDefaults() *TeamLinkAttributes`

NewTeamLinkAttributesWithDefaults instantiates a new TeamLinkAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLabel

`func (o *TeamLinkAttributes) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *TeamLinkAttributes) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *TeamLinkAttributes) SetLabel(v string)`

SetLabel sets Label field to given value.


### GetPosition

`func (o *TeamLinkAttributes) GetPosition() int32`

GetPosition returns the Position field if non-nil, zero value otherwise.

### GetPositionOk

`func (o *TeamLinkAttributes) GetPositionOk() (*int32, bool)`

GetPositionOk returns a tuple with the Position field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPosition

`func (o *TeamLinkAttributes) SetPosition(v int32)`

SetPosition sets Position field to given value.

### HasPosition

`func (o *TeamLinkAttributes) HasPosition() bool`

HasPosition returns a boolean if a field has been set.

### GetTeamId

`func (o *TeamLinkAttributes) GetTeamId() string`

GetTeamId returns the TeamId field if non-nil, zero value otherwise.

### GetTeamIdOk

`func (o *TeamLinkAttributes) GetTeamIdOk() (*string, bool)`

GetTeamIdOk returns a tuple with the TeamId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeamId

`func (o *TeamLinkAttributes) SetTeamId(v string)`

SetTeamId sets TeamId field to given value.

### HasTeamId

`func (o *TeamLinkAttributes) HasTeamId() bool`

HasTeamId returns a boolean if a field has been set.

### GetUrl

`func (o *TeamLinkAttributes) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *TeamLinkAttributes) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *TeamLinkAttributes) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


