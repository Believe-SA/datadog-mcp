# Spec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Annotations** | Pointer to [**[]Annotation**](Annotation.md) | A list of annotations used in the workflow. These are like sticky notes for your workflow! | [optional] 
**ConnectionEnvs** | Pointer to [**[]ConnectionEnv**](ConnectionEnv.md) | A list of connections or connection groups used in the workflow. | [optional] 
**Handle** | Pointer to **string** | Unique identifier used to trigger workflows automatically in Datadog. | [optional] 
**InputSchema** | Pointer to [**InputSchema**](InputSchema.md) |  | [optional] 
**OutputSchema** | Pointer to [**OutputSchema**](OutputSchema.md) |  | [optional] 
**Steps** | Pointer to [**[]Step**](Step.md) | A &#x60;Step&#x60; is a sub-component of a workflow. Each &#x60;Step&#x60; performs an action. | [optional] 
**Triggers** | Pointer to [**[]Trigger**](Trigger.md) | The list of triggers that activate this workflow. At least one trigger is required, and each trigger type may appear at most once. | [optional] 

## Methods

### NewSpec

`func NewSpec() *Spec`

NewSpec instantiates a new Spec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpecWithDefaults

`func NewSpecWithDefaults() *Spec`

NewSpecWithDefaults instantiates a new Spec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAnnotations

`func (o *Spec) GetAnnotations() []Annotation`

GetAnnotations returns the Annotations field if non-nil, zero value otherwise.

### GetAnnotationsOk

`func (o *Spec) GetAnnotationsOk() (*[]Annotation, bool)`

GetAnnotationsOk returns a tuple with the Annotations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnnotations

`func (o *Spec) SetAnnotations(v []Annotation)`

SetAnnotations sets Annotations field to given value.

### HasAnnotations

`func (o *Spec) HasAnnotations() bool`

HasAnnotations returns a boolean if a field has been set.

### GetConnectionEnvs

`func (o *Spec) GetConnectionEnvs() []ConnectionEnv`

GetConnectionEnvs returns the ConnectionEnvs field if non-nil, zero value otherwise.

### GetConnectionEnvsOk

`func (o *Spec) GetConnectionEnvsOk() (*[]ConnectionEnv, bool)`

GetConnectionEnvsOk returns a tuple with the ConnectionEnvs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionEnvs

`func (o *Spec) SetConnectionEnvs(v []ConnectionEnv)`

SetConnectionEnvs sets ConnectionEnvs field to given value.

### HasConnectionEnvs

`func (o *Spec) HasConnectionEnvs() bool`

HasConnectionEnvs returns a boolean if a field has been set.

### GetHandle

`func (o *Spec) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *Spec) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *Spec) SetHandle(v string)`

SetHandle sets Handle field to given value.

### HasHandle

`func (o *Spec) HasHandle() bool`

HasHandle returns a boolean if a field has been set.

### GetInputSchema

`func (o *Spec) GetInputSchema() InputSchema`

GetInputSchema returns the InputSchema field if non-nil, zero value otherwise.

### GetInputSchemaOk

`func (o *Spec) GetInputSchemaOk() (*InputSchema, bool)`

GetInputSchemaOk returns a tuple with the InputSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputSchema

`func (o *Spec) SetInputSchema(v InputSchema)`

SetInputSchema sets InputSchema field to given value.

### HasInputSchema

`func (o *Spec) HasInputSchema() bool`

HasInputSchema returns a boolean if a field has been set.

### GetOutputSchema

`func (o *Spec) GetOutputSchema() OutputSchema`

GetOutputSchema returns the OutputSchema field if non-nil, zero value otherwise.

### GetOutputSchemaOk

`func (o *Spec) GetOutputSchemaOk() (*OutputSchema, bool)`

GetOutputSchemaOk returns a tuple with the OutputSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputSchema

`func (o *Spec) SetOutputSchema(v OutputSchema)`

SetOutputSchema sets OutputSchema field to given value.

### HasOutputSchema

`func (o *Spec) HasOutputSchema() bool`

HasOutputSchema returns a boolean if a field has been set.

### GetSteps

`func (o *Spec) GetSteps() []Step`

GetSteps returns the Steps field if non-nil, zero value otherwise.

### GetStepsOk

`func (o *Spec) GetStepsOk() (*[]Step, bool)`

GetStepsOk returns a tuple with the Steps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSteps

`func (o *Spec) SetSteps(v []Step)`

SetSteps sets Steps field to given value.

### HasSteps

`func (o *Spec) HasSteps() bool`

HasSteps returns a boolean if a field has been set.

### GetTriggers

`func (o *Spec) GetTriggers() []Trigger`

GetTriggers returns the Triggers field if non-nil, zero value otherwise.

### GetTriggersOk

`func (o *Spec) GetTriggersOk() (*[]Trigger, bool)`

GetTriggersOk returns a tuple with the Triggers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggers

`func (o *Spec) SetTriggers(v []Trigger)`

SetTriggers sets Triggers field to given value.

### HasTriggers

`func (o *Spec) HasTriggers() bool`

HasTriggers returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


