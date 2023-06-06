import type {Config} from 'jest';

const config: Config = {
    testEnvironment: 'jsdom',
    transform: {
        '^.+\\.tsx?$': 'ts-jest',
    },
    moduleNameMapper: {
        '\\.(css|less|scss|sass)$': "<rootDir>/src/css/__mocks__/styleMock.js",
    },
    testEnvironmentOptions: {
        customExportConditions: ['react-native'],
    },
    unmockedModulePathPatterns: [
        "<rootDir>/node_modules/react",
        "<rootDir>/node_modules/react-dom",
        "<rootDir>/node_modules/react-addons-test-utils",
        "<rootDir>/node_modules/fbjs"
    ],
    testPathIgnorePatterns: ["/node_modules/", "/unit"],
};

export default config;
