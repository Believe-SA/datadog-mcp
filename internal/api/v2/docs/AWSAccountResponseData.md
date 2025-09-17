# AWSAccountResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**AWSAccountResponseAttributes**](AWSAccountResponseAttributes.md) |  | [optional] 
**Id** | **string** | Unique Datadog ID of the AWS Account Integration Config. To get the config ID for an account, use the [List all AWS integrations](https://docs.datadoghq.com/api/latest/aws-integration/#list-all-aws-integrations) endpoint and query by AWS Account ID. | 
**Type** | [**AWSAccountType**](AWSAccountType.md) |  | [default to ACCOUNT]

## Methods

### NewAWSAccountResponseData

`func NewAWSAccountResponseData(id string, type_ AWSAccountType, ) *AWSAccountResponseData`

NewAWSAccountResponseData instantiates a new AWSAccountResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSAccountResponseDataWithDefaults

`func NewAWSAccountResponseDataWithDefaults() *AWSAccountResponseData`

NewAWSAccountResponseDataWithDefaults instantiates a new AWSAccountResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AWSAccountResponseData) GetAttributes() AWSAccountResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AWSAccountResponseData) GetAttributesOk() (*AWSAccountResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AWSAccountResponseData) SetAttributes(v AWSAccountResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *AWSAccountResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *AWSAccountResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AWSAccountResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AWSAccountResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *AWSAccountResponseData) GetType() AWSAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AWSAccountResponseData) GetTypeOk() (*AWSAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AWSAccountResponseData) SetType(v AWSAccountType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


