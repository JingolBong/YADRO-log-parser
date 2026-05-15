CREATE TABLE logs (
    id serial PRIMARY KEY,
    file_path varchar(255) NOT NULL,
    status varchar(50) NOT NULL,
    nodes_count int default 0,
    port_count int default 0,
    uploaded_date timestamp with time zone default current_timestamp
);

CREATE TABLE nodes (
    log_id INT NOT NULL REFERENCES logs(id) ON DELETE CASCADE,
    node_guid VARCHAR(100) NOT NULL,
    node_type VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    num_ports INT NOT NULL,
    PRIMARY KEY (log_id, node_guid)
);

CREATE TABLE nodes_info (
    log_id INT NOT NULL,
    node_guid VARCHAR(100) NOT NULL,
    details JSONB NOT NULL,
    PRIMARY KEY (log_id, node_guid),
    FOREIGN KEY (log_id, node_guid) REFERENCES nodes(log_id, node_guid) ON DELETE CASCADE
);

CREATE TABLE ports (
    id SERIAL PRIMARY KEY,
    log_id INT NOT NULL,
    node_guid VARCHAR(100) NOT NULL,
    port_num INT NOT NULL,
    status VARCHAR(50) NOT NULL,
    FOREIGN KEY (log_id, node_guid) REFERENCES nodes(log_id, node_guid) ON DELETE CASCADE
);

CREATE INDEX idx_nodes_log_id ON nodes(log_id);
CREATE INDEX idx_ports_log_node ON ports(log_id, node_guid);