# DatasetRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**DatasetAttributesRequest**](DatasetAttributesRequest.md) |  | 
**Type** | [**DatasetType**](DatasetType.md) |  | [default to DATASET]

## Methods

### NewDatasetRequest

`func NewDatasetRequest(attributes DatasetAttributesRequest, type_ DatasetType, ) *DatasetRequest`

NewDatasetRequest instantiates a new DatasetRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDatasetRequestWithDefaults

`func NewDatasetRequestWithDefaults() *DatasetRequest`

NewDatasetRequestWithDefaults instantiates a new DatasetRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *DatasetRequest) GetAttributes() DatasetAttributesRequest`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *DatasetRequest) GetAttributesOk() (*DatasetAttributesRequest, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *DatasetRequest) SetAttributes(v DatasetAttributesRequest)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *DatasetRequest) GetType() DatasetType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DatasetRequest) GetTypeOk() (*DatasetType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DatasetRequest) SetType(v DatasetType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


