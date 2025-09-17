# AWSLogsServicesResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**AWSLogsServicesResponseAttributes**](AWSLogsServicesResponseAttributes.md) |  | [optional] 
**Id** | **string** | The &#x60;AWSLogsServicesResponseData&#x60; &#x60;id&#x60;. | [default to "logs_services"]
**Type** | [**AWSLogsServicesResponseDataType**](AWSLogsServicesResponseDataType.md) |  | [default to LOGS_SERVICES]

## Methods

### NewAWSLogsServicesResponseData

`func NewAWSLogsServicesResponseData(id string, type_ AWSLogsServicesResponseDataType, ) *AWSLogsServicesResponseData`

NewAWSLogsServicesResponseData instantiates a new AWSLogsServicesResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSLogsServicesResponseDataWithDefaults

`func NewAWSLogsServicesResponseDataWithDefaults() *AWSLogsServicesResponseData`

NewAWSLogsServicesResponseDataWithDefaults instantiates a new AWSLogsServicesResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AWSLogsServicesResponseData) GetAttributes() AWSLogsServicesResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AWSLogsServicesResponseData) GetAttributesOk() (*AWSLogsServicesResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AWSLogsServicesResponseData) SetAttributes(v AWSLogsServicesResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *AWSLogsServicesResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *AWSLogsServicesResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AWSLogsServicesResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AWSLogsServicesResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *AWSLogsServicesResponseData) GetType() AWSLogsServicesResponseDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AWSLogsServicesResponseData) GetTypeOk() (*AWSLogsServicesResponseDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AWSLogsServicesResponseData) SetType(v AWSLogsServicesResponseDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


