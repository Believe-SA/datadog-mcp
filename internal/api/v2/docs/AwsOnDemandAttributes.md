# AwsOnDemandAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Arn** | Pointer to **string** | The arn of the resource to scan. | [optional] 
**AssignedAt** | Pointer to **string** | Specifies the assignment timestamp if the task has been already assigned to a scanner. | [optional] 
**CreatedAt** | Pointer to **string** | The task submission timestamp. | [optional] 
**Status** | Pointer to **string** | Indicates the status of the task. QUEUED: the task has been submitted successfully and the resource has not been assigned to a scanner yet. ASSIGNED: the task has been assigned. ABORTED: the scan has been aborted after a period of time due to technical reasons, such as resource not found, insufficient permissions, or the absence of a configured scanner. | [optional] 

## Methods

### NewAwsOnDemandAttributes

`func NewAwsOnDemandAttributes() *AwsOnDemandAttributes`

NewAwsOnDemandAttributes instantiates a new AwsOnDemandAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsOnDemandAttributesWithDefaults

`func NewAwsOnDemandAttributesWithDefaults() *AwsOnDemandAttributes`

NewAwsOnDemandAttributesWithDefaults instantiates a new AwsOnDemandAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetArn

`func (o *AwsOnDemandAttributes) GetArn() string`

GetArn returns the Arn field if non-nil, zero value otherwise.

### GetArnOk

`func (o *AwsOnDemandAttributes) GetArnOk() (*string, bool)`

GetArnOk returns a tuple with the Arn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArn

`func (o *AwsOnDemandAttributes) SetArn(v string)`

SetArn sets Arn field to given value.

### HasArn

`func (o *AwsOnDemandAttributes) HasArn() bool`

HasArn returns a boolean if a field has been set.

### GetAssignedAt

`func (o *AwsOnDemandAttributes) GetAssignedAt() string`

GetAssignedAt returns the AssignedAt field if non-nil, zero value otherwise.

### GetAssignedAtOk

`func (o *AwsOnDemandAttributes) GetAssignedAtOk() (*string, bool)`

GetAssignedAtOk returns a tuple with the AssignedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignedAt

`func (o *AwsOnDemandAttributes) SetAssignedAt(v string)`

SetAssignedAt sets AssignedAt field to given value.

### HasAssignedAt

`func (o *AwsOnDemandAttributes) HasAssignedAt() bool`

HasAssignedAt returns a boolean if a field has been set.

### GetCreatedAt

`func (o *AwsOnDemandAttributes) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *AwsOnDemandAttributes) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *AwsOnDemandAttributes) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *AwsOnDemandAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetStatus

`func (o *AwsOnDemandAttributes) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AwsOnDemandAttributes) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AwsOnDemandAttributes) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AwsOnDemandAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


