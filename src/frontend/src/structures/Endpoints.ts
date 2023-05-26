const apiBase = process.env.API_BASE_URL || 'http://localhost:8080';

// Workflow endpoints
export const getAllWorkflowsEndpoint = apiBase + '/getAllWorkflows';
export const getAllWorkflowsInfoEndpoint = apiBase + '/getAllWorkflowsInfo';
export const getWorkflowByIdAndLanguageEndpoint = apiBase + '/getWorkflowByIdAndLanguage';
export const createWorkflowEndpoint = apiBase + '/createWorkflow';
export const overwriteWorkflowEndpoint = apiBase + '/overwriteWorkflow';
export const deleteWorkflowEndpoint = apiBase + '/deleteWorkflow';

// Hint endpoints
export const getAllHintsEndpoint = apiBase + '/getAllHints';
export const getAllHintsInfoEndpoint = apiBase + '/getAllHintsInfo';
export const getHintByIdAndLanguageEndpoint = apiBase + '/getHintByIdAndLanguage';
export const createHintEndpoint = apiBase + '/createHint';
export const overwriteHintEndpoint = apiBase + '/overwriteHint';
export const deleteHintEndpoint = apiBase + '/deleteHint';
