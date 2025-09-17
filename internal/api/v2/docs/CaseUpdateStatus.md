# CaseUpdateStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**CaseUpdateStatusAttributes**](CaseUpdateStatusAttributes.md) |  | 
**Type** | [**CaseResourceType**](CaseResourceType.md) |  | [default to CASE]

## Methods

### NewCaseUpdateStatus

`func NewCaseUpdateStatus(attributes CaseUpdateStatusAttributes, type_ CaseResourceType, ) *CaseUpdateStatus`

NewCaseUpdateStatus instantiates a new CaseUpdateStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCaseUpdateStatusWithDefaults

`func NewCaseUpdateStatusWithDefaults() *CaseUpdateStatus`

NewCaseUpdateStatusWithDefaults instantiates a new CaseUpdateStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CaseUpdateStatus) GetAttributes() CaseUpdateStatusAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CaseUpdateStatus) GetAttributesOk() (*CaseUpdateStatusAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CaseUpdateStatus) SetAttributes(v CaseUpdateStatusAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *CaseUpdateStatus) GetType() CaseResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CaseUpdateStatus) GetTypeOk() (*CaseResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CaseUpdateStatus) SetType(v CaseResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


