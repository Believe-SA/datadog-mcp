# AlertEventCustomAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Custom** | Pointer to **map[string]interface{}** | Free form JSON object for arbitrary data. Supports up to 100 properties per object and a maximum nesting depth of 10 levels. | [optional] 
**Links** | Pointer to [**[]AlertEventCustomAttributesLinksItems**](AlertEventCustomAttributesLinksItems.md) | The links related to the event. Maximum of 20 links allowed. | [optional] 
**Priority** | Pointer to [**AlertEventCustomAttributesPriority**](AlertEventCustomAttributesPriority.md) |  | [optional] [default to PRIORITY_FIVE]
**Status** | [**AlertEventCustomAttributesStatus**](AlertEventCustomAttributesStatus.md) |  | 

## Methods

### NewAlertEventCustomAttributes

`func NewAlertEventCustomAttributes(status AlertEventCustomAttributesStatus, ) *AlertEventCustomAttributes`

NewAlertEventCustomAttributes instantiates a new AlertEventCustomAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertEventCustomAttributesWithDefaults

`func NewAlertEventCustomAttributesWithDefaults() *AlertEventCustomAttributes`

NewAlertEventCustomAttributesWithDefaults instantiates a new AlertEventCustomAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustom

`func (o *AlertEventCustomAttributes) GetCustom() map[string]interface{}`

GetCustom returns the Custom field if non-nil, zero value otherwise.

### GetCustomOk

`func (o *AlertEventCustomAttributes) GetCustomOk() (*map[string]interface{}, bool)`

GetCustomOk returns a tuple with the Custom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustom

`func (o *AlertEventCustomAttributes) SetCustom(v map[string]interface{})`

SetCustom sets Custom field to given value.

### HasCustom

`func (o *AlertEventCustomAttributes) HasCustom() bool`

HasCustom returns a boolean if a field has been set.

### GetLinks

`func (o *AlertEventCustomAttributes) GetLinks() []AlertEventCustomAttributesLinksItems`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AlertEventCustomAttributes) GetLinksOk() (*[]AlertEventCustomAttributesLinksItems, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AlertEventCustomAttributes) SetLinks(v []AlertEventCustomAttributesLinksItems)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AlertEventCustomAttributes) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetPriority

`func (o *AlertEventCustomAttributes) GetPriority() AlertEventCustomAttributesPriority`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *AlertEventCustomAttributes) GetPriorityOk() (*AlertEventCustomAttributesPriority, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *AlertEventCustomAttributes) SetPriority(v AlertEventCustomAttributesPriority)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *AlertEventCustomAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetStatus

`func (o *AlertEventCustomAttributes) GetStatus() AlertEventCustomAttributesStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AlertEventCustomAttributes) GetStatusOk() (*AlertEventCustomAttributesStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AlertEventCustomAttributes) SetStatus(v AlertEventCustomAttributesStatus)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


