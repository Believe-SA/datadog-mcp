# AWSAccountsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]AWSAccountResponseData**](AWSAccountResponseData.md) | List of AWS Account Integration Configs. | 

## Methods

### NewAWSAccountsResponse

`func NewAWSAccountsResponse(data []AWSAccountResponseData, ) *AWSAccountsResponse`

NewAWSAccountsResponse instantiates a new AWSAccountsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSAccountsResponseWithDefaults

`func NewAWSAccountsResponseWithDefaults() *AWSAccountsResponse`

NewAWSAccountsResponseWithDefaults instantiates a new AWSAccountsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *AWSAccountsResponse) GetData() []AWSAccountResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *AWSAccountsResponse) GetDataOk() (*[]AWSAccountResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *AWSAccountsResponse) SetData(v []AWSAccountResponseData)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


