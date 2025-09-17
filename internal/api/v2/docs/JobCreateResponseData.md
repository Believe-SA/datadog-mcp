# JobCreateResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | ID of the created job. | [optional] 
**Type** | Pointer to [**HistoricalJobDataType**](HistoricalJobDataType.md) |  | [optional] 

## Methods

### NewJobCreateResponseData

`func NewJobCreateResponseData() *JobCreateResponseData`

NewJobCreateResponseData instantiates a new JobCreateResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewJobCreateResponseDataWithDefaults

`func NewJobCreateResponseDataWithDefaults() *JobCreateResponseData`

NewJobCreateResponseDataWithDefaults instantiates a new JobCreateResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *JobCreateResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *JobCreateResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *JobCreateResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *JobCreateResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *JobCreateResponseData) GetType() HistoricalJobDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *JobCreateResponseData) GetTypeOk() (*HistoricalJobDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *JobCreateResponseData) SetType(v HistoricalJobDataType)`

SetType sets Type field to given value.

### HasType

`func (o *JobCreateResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


