//! Application layer: the normalization use case and the dispatcher.
//! Never imports `infrastructure` or `api`; uses domain ports for inversion.

pub mod dispatcher;
pub mod normalization;
