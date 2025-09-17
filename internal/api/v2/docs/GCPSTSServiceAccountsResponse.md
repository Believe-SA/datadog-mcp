# GCPSTSServiceAccountsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]GCPSTSServiceAccount**](GCPSTSServiceAccount.md) | Array of GCP STS enabled service accounts. | [optional] 

## Methods

### NewGCPSTSServiceAccountsResponse

`func NewGCPSTSServiceAccountsResponse() *GCPSTSServiceAccountsResponse`

NewGCPSTSServiceAccountsResponse instantiates a new GCPSTSServiceAccountsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGCPSTSServiceAccountsResponseWithDefaults

`func NewGCPSTSServiceAccountsResponseWithDefaults() *GCPSTSServiceAccountsResponse`

NewGCPSTSServiceAccountsResponseWithDefaults instantiates a new GCPSTSServiceAccountsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *GCPSTSServiceAccountsResponse) GetData() []GCPSTSServiceAccount`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GCPSTSServiceAccountsResponse) GetDataOk() (*[]GCPSTSServiceAccount, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GCPSTSServiceAccountsResponse) SetData(v []GCPSTSServiceAccount)`

SetData sets Data field to given value.

### HasData

`func (o *GCPSTSServiceAccountsResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


