# OrgConfigListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]OrgConfigRead**](OrgConfigRead.md) | An array of Org Configs. | 

## Methods

### NewOrgConfigListResponse

`func NewOrgConfigListResponse(data []OrgConfigRead, ) *OrgConfigListResponse`

NewOrgConfigListResponse instantiates a new OrgConfigListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrgConfigListResponseWithDefaults

`func NewOrgConfigListResponseWithDefaults() *OrgConfigListResponse`

NewOrgConfigListResponseWithDefaults instantiates a new OrgConfigListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *OrgConfigListResponse) GetData() []OrgConfigRead`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *OrgConfigListResponse) GetDataOk() (*[]OrgConfigRead, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *OrgConfigListResponse) SetData(v []OrgConfigRead)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


