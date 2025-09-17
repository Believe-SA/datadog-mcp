# MonitorType

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **int64** | The POSIX timestamp of the monitor&#39;s creation in nanoseconds. | [optional] 
**GroupStatus** | Pointer to **int32** | Monitor group status used when there is no &#x60;result_groups&#x60;. | [optional] 
**Groups** | Pointer to **[]string** | Groups to which the monitor belongs. | [optional] 
**Id** | Pointer to **int64** | The monitor ID. | [optional] 
**Message** | Pointer to **string** | The monitor message. | [optional] 
**Modified** | Pointer to **int64** | The monitor&#39;s last-modified timestamp. | [optional] 
**Name** | Pointer to **string** | The monitor name. | [optional] 
**Query** | Pointer to **string** | The query that triggers the alert. | [optional] 
**Tags** | Pointer to **[]string** | A list of tags attached to the monitor. | [optional] 
**TemplatedName** | Pointer to **string** | The templated name of the monitor before resolving any template variables. | [optional] 
**Type** | Pointer to **string** | The monitor type. | [optional] 

## Methods

### NewMonitorType

`func NewMonitorType() *MonitorType`

NewMonitorType instantiates a new MonitorType object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorTypeWithDefaults

`func NewMonitorTypeWithDefaults() *MonitorType`

NewMonitorTypeWithDefaults instantiates a new MonitorType object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *MonitorType) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *MonitorType) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *MonitorType) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *MonitorType) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetGroupStatus

`func (o *MonitorType) GetGroupStatus() int32`

GetGroupStatus returns the GroupStatus field if non-nil, zero value otherwise.

### GetGroupStatusOk

`func (o *MonitorType) GetGroupStatusOk() (*int32, bool)`

GetGroupStatusOk returns a tuple with the GroupStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupStatus

`func (o *MonitorType) SetGroupStatus(v int32)`

SetGroupStatus sets GroupStatus field to given value.

### HasGroupStatus

`func (o *MonitorType) HasGroupStatus() bool`

HasGroupStatus returns a boolean if a field has been set.

### GetGroups

`func (o *MonitorType) GetGroups() []string`

GetGroups returns the Groups field if non-nil, zero value otherwise.

### GetGroupsOk

`func (o *MonitorType) GetGroupsOk() (*[]string, bool)`

GetGroupsOk returns a tuple with the Groups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroups

`func (o *MonitorType) SetGroups(v []string)`

SetGroups sets Groups field to given value.

### HasGroups

`func (o *MonitorType) HasGroups() bool`

HasGroups returns a boolean if a field has been set.

### GetId

`func (o *MonitorType) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MonitorType) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MonitorType) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *MonitorType) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMessage

`func (o *MonitorType) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *MonitorType) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *MonitorType) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *MonitorType) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetModified

`func (o *MonitorType) GetModified() int64`

GetModified returns the Modified field if non-nil, zero value otherwise.

### GetModifiedOk

`func (o *MonitorType) GetModifiedOk() (*int64, bool)`

GetModifiedOk returns a tuple with the Modified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModified

`func (o *MonitorType) SetModified(v int64)`

SetModified sets Modified field to given value.

### HasModified

`func (o *MonitorType) HasModified() bool`

HasModified returns a boolean if a field has been set.

### GetName

`func (o *MonitorType) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MonitorType) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MonitorType) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *MonitorType) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQuery

`func (o *MonitorType) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *MonitorType) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *MonitorType) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *MonitorType) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetTags

`func (o *MonitorType) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *MonitorType) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *MonitorType) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *MonitorType) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTemplatedName

`func (o *MonitorType) GetTemplatedName() string`

GetTemplatedName returns the TemplatedName field if non-nil, zero value otherwise.

### GetTemplatedNameOk

`func (o *MonitorType) GetTemplatedNameOk() (*string, bool)`

GetTemplatedNameOk returns a tuple with the TemplatedName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplatedName

`func (o *MonitorType) SetTemplatedName(v string)`

SetTemplatedName sets TemplatedName field to given value.

### HasTemplatedName

`func (o *MonitorType) HasTemplatedName() bool`

HasTemplatedName returns a boolean if a field has been set.

### GetType

`func (o *MonitorType) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorType) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorType) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *MonitorType) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


