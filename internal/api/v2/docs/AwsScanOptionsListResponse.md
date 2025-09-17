# AwsScanOptionsListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]AwsScanOptionsData**](AwsScanOptionsData.md) | A list of AWS scan options. | [optional] 

## Methods

### NewAwsScanOptionsListResponse

`func NewAwsScanOptionsListResponse() *AwsScanOptionsListResponse`

NewAwsScanOptionsListResponse instantiates a new AwsScanOptionsListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsScanOptionsListResponseWithDefaults

`func NewAwsScanOptionsListResponseWithDefaults() *AwsScanOptionsListResponse`

NewAwsScanOptionsListResponseWithDefaults instantiates a new AwsScanOptionsListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *AwsScanOptionsListResponse) GetData() []AwsScanOptionsData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *AwsScanOptionsListResponse) GetDataOk() (*[]AwsScanOptionsData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *AwsScanOptionsListResponse) SetData(v []AwsScanOptionsData)`

SetData sets Data field to given value.

### HasData

`func (o *AwsScanOptionsListResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


