# TeamRoutingRules

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**TeamRoutingRulesData**](TeamRoutingRulesData.md) |  | [optional] 
**Included** | Pointer to [**[]RoutingRule**](RoutingRule.md) | Provides related routing rules or other included resources. | [optional] 

## Methods

### NewTeamRoutingRules

`func NewTeamRoutingRules() *TeamRoutingRules`

NewTeamRoutingRules instantiates a new TeamRoutingRules object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamRoutingRulesWithDefaults

`func NewTeamRoutingRulesWithDefaults() *TeamRoutingRules`

NewTeamRoutingRulesWithDefaults instantiates a new TeamRoutingRules object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *TeamRoutingRules) GetData() TeamRoutingRulesData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *TeamRoutingRules) GetDataOk() (*TeamRoutingRulesData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *TeamRoutingRules) SetData(v TeamRoutingRulesData)`

SetData sets Data field to given value.

### HasData

`func (o *TeamRoutingRules) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *TeamRoutingRules) GetIncluded() []RoutingRule`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *TeamRoutingRules) GetIncludedOk() (*[]RoutingRule, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *TeamRoutingRules) SetIncluded(v []RoutingRule)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *TeamRoutingRules) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


