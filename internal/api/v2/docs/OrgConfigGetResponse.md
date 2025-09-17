# OrgConfigGetResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**OrgConfigRead**](OrgConfigRead.md) |  | 

## Methods

### NewOrgConfigGetResponse

`func NewOrgConfigGetResponse(data OrgConfigRead, ) *OrgConfigGetResponse`

NewOrgConfigGetResponse instantiates a new OrgConfigGetResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrgConfigGetResponseWithDefaults

`func NewOrgConfigGetResponseWithDefaults() *OrgConfigGetResponse`

NewOrgConfigGetResponseWithDefaults instantiates a new OrgConfigGetResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *OrgConfigGetResponse) GetData() OrgConfigRead`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *OrgConfigGetResponse) GetDataOk() (*OrgConfigRead, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *OrgConfigGetResponse) SetData(v OrgConfigRead)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


