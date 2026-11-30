# Contributing Guidelines

Thank you for your interest in contributing to this project!

Contributions, bug reports, feature suggestions, and improvements are welcome. However, please read these guidelines before submitting any contributions.

## 1. Project Usage and Restrictions

This repository is publicly available for viewing, learning about the project, and contributing to its development.

By accessing this repository, you acknowledge that:
- You may view and inspect the source code. 
- You may submit issues, suggestions, and pull requests. 
- You may not use this project's source code in your own projects. 
- You may not redistribute, republish, sublicense, or commercially exploit the code. 
- You may not create independent projects, products, or services based on this code without prior written permission from the copyright holder.

All rights are reserved by the project owner unless explicitly stated otherwise.

## 2. Submitting Contributions

You are welcome to contribute through:
- Bug fixes 
- Feature improvements 
- Documentation updates 
- Performance improvements 
- Code quality improvements

To submit a contribution:
- Fork the repository. 
- Create a branch for your changes. 
- Make your changes. 
- Submit a pull request describing your contribution. 
- Wait for review and approval.

## 3. Contributor License Agreement (CLA)

All contributors must agree to the project's Contributor License Agreement (CLA) before their contributions can be accepted.

By submitting a pull request, you acknowledge that you have read and agree to the CLA.

The project owner reserves the right to reject contributions that do not comply with these guidelines.

## 4. Ownership and Rights

Contributors retain ownership of their original contributions.

However, by agreeing to the CLA, contributors grant the project owner the rights specified in that agreement, including the right to use, modify, incorporate, distribute, and maintain accepted contributions as part of this project.

Contributing does not grant permission to use the project's codebase outside its original project.

## 5. Questions

If you have questions about contributing or licensing, please open a GitHub issue or contact the project owner.

Thank you for helping improve the project!

## 6. Commit Message Convention

This project follows Conventional Commits.

Please use the following format for commit messages:

```text
<type>(<optional scope>)<optional !>: <description>

<optional body>
```

### Rules
- type: is required and should be one of the [allowed types](#allowed-types).
- scope: is optional
- !: is breaking commit alert. [See information...](#breaking-changes)
  - if change might affect other areas or creates a change on how developers use something previously existing it should be added
  - after that inside the body `BREAKING CHANGE: <change>` should be added
- description: is required 
  - should be all lowercase
  - shouldn't end with '.' or ','
- body: is optional can be used to explain the changes

### Examples

```text
feat: add notification system

+ Add NotificationPanel component
+ Update MainLayout to include notifications
---
fix(auth): update register form to check email validation
---
feat(components)!: change section component props

BREAKING CHANGE: section component needs a title prop as requirement
```

### Allowed Types

| **Type**     | **Usage**                              |
|----------|------------------------------------|
| feat     | A new feature                      |
| fix      | A bug fix                          |
| docs     | Documentation changes              |
| refactor | Code restructuring                 |
| perf     | Performance improvements           |
| test     | Test-related changes               |
| style    | Code formatting changes            |
| chore    | Maintenance tasks                  |
| build    | Build system or dependency changes |
| ci       | CI/CD changes                      |
| revert   | Reverting previous commits         |

### Breaking Changes

Use `!` after the commit type or scope to indicate breaking changes.

Include a `BREAKING CHANGE:` explanation in the commit body when necessary.