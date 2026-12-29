import React from 'react';

export default class TextArea extends React.Component {
  constructor(props) {
    super(props);
    this.ref = React.createRef();
  }

  componentDidMount() {
    setTimeout(() => {
      window.M.updateTextFields();
      if (this.ref.current) {
        window.M.textareaAutoResize(this.ref.current);
      }
    }, 0);
  }

  render () {
    const {
      id,
      className,
      label,
      onChange,
      value,
      error,
      icon
    } = this.props;

    return (
      <div className={`cp-text-area input-field ${className}`}>
        {icon && (<i className="material-icons prefix">{icon}</i>)}
        <textarea
          id={id}
          ref={this.ref}
          className={`materialize-textarea ${error ? 'invalid' : ''}`}
          value={value}
          onChange={(e) => onChange(e.target.value)} />
        <label htmlFor={id}>{label}</label>
        <span className="helper-text" data-error={error} />
      </div>
    );
  }
}
