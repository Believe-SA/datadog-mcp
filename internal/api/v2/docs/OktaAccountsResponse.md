# OktaAccountsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]OktaAccountResponseData**](OktaAccountResponseData.md) | List of Okta accounts. | [optional] 

## Methods

### NewOktaAccountsResponse

`func NewOktaAccountsResponse() *OktaAccountsResponse`

NewOktaAccountsResponse instantiates a new OktaAccountsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOktaAccountsResponseWithDefaults

`func NewOktaAccountsResponseWithDefaults() *OktaAccountsResponse`

NewOktaAccountsResponseWithDefaults instantiates a new OktaAccountsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *OktaAccountsResponse) GetData() []OktaAccountResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *OktaAccountsResponse) GetDataOk() (*[]OktaAccountResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *OktaAccountsResponse) SetData(v []OktaAccountResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *OktaAccountsResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


