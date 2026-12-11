import { ContainerNode, EndpointNode, ResourceNode } from "./nodes"
import { RxEdge } from "./RxEdge"

export const nodeTypes = { resource: ResourceNode, container: ContainerNode, endpoint: EndpointNode }
export const edgeTypes = { rx: RxEdge }
