# JobDefinitionFromRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **int64** | Starting time of data analyzed by the job. | 
**Id** | **string** | ID of the detection rule used to create the job. | 
**Index** | **string** | Index used to load the data. | 
**Notifications** | Pointer to **[]string** | Notifications sent when the job is completed. | [optional] 
**To** | **int64** | Ending time of data analyzed by the job. | 

## Methods

### NewJobDefinitionFromRule

`func NewJobDefinitionFromRule(from int64, id string, index string, to int64, ) *JobDefinitionFromRule`

NewJobDefinitionFromRule instantiates a new JobDefinitionFromRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJobDefinitionFromRuleWithDefaults

`func NewJobDefinitionFromRuleWithDefaults() *JobDefinitionFromRule`

NewJobDefinitionFromRuleWithDefaults instantiates a new JobDefinitionFromRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *JobDefinitionFromRule) GetFrom() int64`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *JobDefinitionFromRule) GetFromOk() (*int64, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *JobDefinitionFromRule) SetFrom(v int64)`

SetFrom sets From field to given value.


### GetId

`func (o *JobDefinitionFromRule) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *JobDefinitionFromRule) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *JobDefinitionFromRule) SetId(v string)`

SetId sets Id field to given value.


### GetIndex

`func (o *JobDefinitionFromRule) GetIndex() string`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *JobDefinitionFromRule) GetIndexOk() (*string, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *JobDefinitionFromRule) SetIndex(v string)`

SetIndex sets Index field to given value.


### GetNotifications

`func (o *JobDefinitionFromRule) GetNotifications() []string`

GetNotifications returns the Notifications field if non-nil, zero value otherwise.

### GetNotificationsOk

`func (o *JobDefinitionFromRule) GetNotificationsOk() (*[]string, bool)`

GetNotificationsOk returns a tuple with the Notifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifications

`func (o *JobDefinitionFromRule) SetNotifications(v []string)`

SetNotifications sets Notifications field to given value.

### HasNotifications

`func (o *JobDefinitionFromRule) HasNotifications() bool`

HasNotifications returns a boolean if a field has been set.

### GetTo

`func (o *JobDefinitionFromRule) GetTo() int64`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *JobDefinitionFromRule) GetToOk() (*int64, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *JobDefinitionFromRule) SetTo(v int64)`

SetTo sets To field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


