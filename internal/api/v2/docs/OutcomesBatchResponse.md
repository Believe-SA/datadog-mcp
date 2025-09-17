# OutcomesBatchResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]OutcomesResponseDataItem**](OutcomesResponseDataItem.md) | List of rule outcomes which were affected during the bulk operation. | 
**Meta** | [**OutcomesBatchResponseMeta**](OutcomesBatchResponseMeta.md) |  | 

## Methods

### NewOutcomesBatchResponse

`func NewOutcomesBatchResponse(data []OutcomesResponseDataItem, meta OutcomesBatchResponseMeta, ) *OutcomesBatchResponse`

NewOutcomesBatchResponse instantiates a new OutcomesBatchResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOutcomesBatchResponseWithDefaults

`func NewOutcomesBatchResponseWithDefaults() *OutcomesBatchResponse`

NewOutcomesBatchResponseWithDefaults instantiates a new OutcomesBatchResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *OutcomesBatchResponse) GetData() []OutcomesResponseDataItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *OutcomesBatchResponse) GetDataOk() (*[]OutcomesResponseDataItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *OutcomesBatchResponse) SetData(v []OutcomesResponseDataItem)`

SetData sets Data field to given value.


### GetMeta

`func (o *OutcomesBatchResponse) GetMeta() OutcomesBatchResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *OutcomesBatchResponse) GetMetaOk() (*OutcomesBatchResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *OutcomesBatchResponse) SetMeta(v OutcomesBatchResponseMeta)`

SetMeta sets Meta field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


