// TODO: verify that the endpoints are correctly formatted (check api)
const apiBase = process.env.API_BASE_URL || 'http://localhost:8080';

// Workflow endpoints
export const getAllWorkflowsEndpoint = apiBase + '/getAllWorkflows';
export const getAllWorkflowsInfoEndpoint = apiBase + '/getAllWorkflowsInfo';
export const getWorkflowById = (url: string, startElement: string) => {
    return apiBase + '/getWorkflowById?url=' + url + '&startElement=' + startElement;
};
export const getWorkflowByIdAndLanguageEndpoint = (url: string, startElement: string, language: string) => {
    return apiBase + '/getWorkflowByIdAndLanguage?url=' + url + '&startElement=' + startElement + '&language=' + language;
};
export const createWorkflowEndpoint = apiBase + '/createWorkflow';
export const replaceWorkflowEndpoint = apiBase + '/replaceWorkflow';
export const overwriteWorkflowEndpoint = apiBase + '/overwriteWorkflow';
export const deleteWorkflowEndpoint = (url: string, startElement: string) => {
    return apiBase + '/deleteWorkflow?url=' + url + '&startElement=' + startElement;
};
export const generateWorkflowsEndpoint = apiBase + '/generateWorkflows';

// Hint endpoints
export const getAllHintsEndpoint = apiBase + '/getAllHints';
export const getAllHintsInfoEndpoint = apiBase + '/getAllHintsInfo';
export const getHintByIdEndpoint = (url: string, startElement: string) => {
    return apiBase + '/getHintById?url=' + url + '&startElement=' + startElement;
};
export const getHintByIdAndLanguageEndpoint = (url: string, startElement: string, language: string) => { 
    return apiBase + '/getHintByIdAndLanguage?url=' + url + '&startElement=' + startElement + '&language=' + language;
};
export const createHintEndpoint = apiBase + '/createHint';
export const replaceHintEndpoint = apiBase + "/replaceHint"
export const overwriteHintEndpoint = apiBase + '/overwriteHint';
export const deleteHintEndpoint = (url: string, startElement: string) => {
    return apiBase + '/deleteHint?url=' + url + '&startElement=' + startElement;
};
export const generateHintsEndpoint = apiBase + '/generateHints';
