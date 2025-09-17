# OpsgenieServicesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]OpsgenieServiceResponseData**](OpsgenieServiceResponseData.md) | An array of Opsgenie services. | 

## Methods

### NewOpsgenieServicesResponse

`func NewOpsgenieServicesResponse(data []OpsgenieServiceResponseData, ) *OpsgenieServicesResponse`

NewOpsgenieServicesResponse instantiates a new OpsgenieServicesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpsgenieServicesResponseWithDefaults

`func NewOpsgenieServicesResponseWithDefaults() *OpsgenieServicesResponse`

NewOpsgenieServicesResponseWithDefaults instantiates a new OpsgenieServicesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *OpsgenieServicesResponse) GetData() []OpsgenieServiceResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *OpsgenieServicesResponse) GetDataOk() (*[]OpsgenieServiceResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *OpsgenieServicesResponse) SetData(v []OpsgenieServiceResponseData)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


