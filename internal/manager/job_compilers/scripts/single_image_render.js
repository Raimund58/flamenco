const JOB_TYPE = {
  label: "Single Image Render",
  description: "Distributed rendering of a single image.",
  settings: [
    // Settings for artists to determine:
    {
      key: "tile_size_x",
      type: "int32",
      default: 64,
      description: "Tile size in pixels for the X axis"
    },
    {
      key: "tile_size_y",
      type: "int32",
      default: 64,
      description: "Tile size in pixels for the Y axis"
    },
    {
      key: "frame", type: "int32", required: true,
      eval: "C.scene.frame_current",
      description: "Frame to render. Examples: '47', '1'"
    },

    // render_output_root + add_path_components determine the value of render_output_path.
    {
      key: "render_output_root",
      type: "string",
      subtype: "dir_path",
      required: true,
      visible: "submission",
      description: "Base directory of where render output is stored. Will have some job-specific parts appended to it"
    },
    {
      key: "add_path_components",
      type: "int32",
      required: true,
      default: 0,
      propargs: {min: 0, max: 32},
      visible: "submission",
      description: "Number of path components of the current blend file to use in the render output path"
    },
    {
      key: "render_output_path", type: "string", subtype: "file_path", editable: false,
      eval: "str(Path(abspath(settings.render_output_root), last_n_dir_parts(settings.add_path_components), jobname, '{timestamp}', '######'))",
      description: "Final file path of where render output will be saved"
    },

    // Automatically evaluated settings:
    {
      key: "blendfile",
      type: "string",
      required: true,
      description: "Path of the Blend file to render",
      visible: "web"
    },
    {
      key: "format",
      type: "string",
      required: true,
      eval: "C.scene.render.image_settings.file_format",
      visible: "web"
    },
    {
      key: "image_file_extension",
      type: "string",
      required: true,
      eval: "C.scene.render.file_extension",
      visible: "hidden",
      description: "File extension used when rendering images"
    },
    {
      key: "resolution_x",
      type: "int32",
      required: true,
      eval: "C.scene.render.resolution_x",
      visible: "hidden",
      description: "Resolution X"
    },
    {
      key: "resolution_y",
      type: "int32",
      required: true,
      eval: "C.scene.render.resolution_y",
      visible: "hidden",
      description: "Resolution Y"
    },
  ]
};

function compileJob(job) {
  print("Single Image Render job submitted");
  print("job: ", job);

  const settings = job.settings;
  const renderOutput = renderOutputPath(job);

  // Make sure that when the job is investigated later, it shows the
  // actually-used render output:
  settings.render_output_path = renderOutput;

  const renderDir = path.dirname(renderOutput);
  const renderTasks = authorRenderTasks(settings, renderDir, renderOutput);
  const mergeTask = authorMergeTask(settings, renderDir);

  for (const rt of renderTasks) {
    job.addTask(rt);
  }
  if (mergeTask) {
    // If there is a merge task, all other tasks have to be done first.
    for (const rt of renderTasks) {
      mergeTask.addDependency(rt);
    }
    job.addTask(mergeTask);
  }
}

// Do field replacement on the render output path.
function renderOutputPath(job) {
  let path = job.settings.render_output_path;
  if (!path) {
    throw "no render_output_path setting!";
  }
  return path.replace(/{([^}]+)}/g, (match, group0) => {
    switch (group0) {
      case "timestamp":
        return formatTimestampLocal(job.created);
      default:
        return match;
    }
  });
}

function calcBorders(tileSizeX, tileSizeY, width, height) {
  let borders = [];
  for (let y = 0; y < height; y += tileSizeY) {
    for (let x = 0; x < width; x += tileSizeX) {
      borders.push([x, y, Math.min(x + tileSizeX, width), Math.min(y + tileSizeY, height)]);
    }
  }
  print("borders: ", borders);
  return borders;
}

function authorRenderTasks(settings, renderDir, renderOutput) {
  print("authorRenderTasks(", renderDir, renderOutput, ")");
  let renderTasks = [];
  let borders = calcBorders(settings.tile_size_x, settings.tile_size_y, settings.resolution_x, settings.resolution_y);
  for (let border of borders) {
    const task = author.Task(`render-${border[0]}-${border[1]}`, "blender");
    let pythonExpr = `import bpy

render = bpy.context.scene.render
render.image_settings.file_format = 'OPEN_EXR_MULTILAYER'
render.use_compositing = False
overscan = 16

render.border_min_x = max(${border[0]} - overscan, 0) / ${settings.resolution_x}
render.border_min_y = max(${border[1]} - overscan, 0) / ${settings.resolution_y}
render.border_max_x = min(${border[2]} + overscan, ${settings.resolution_x}) / ${settings.resolution_x}
render.border_max_y = min(${border[3]} + overscan, ${settings.resolution_x}) / ${settings.resolution_y}
render.use_border = True
render.use_crop_to_border = True
bpy.ops.render.render(write_still=True)`
    const command = author.Command("blender-render", {
      exe: "{blender}",
      exeArgs: "{blenderArgs}",
      argsBefore: [],
      blendfile: settings.blendfile,
      args: [
        "--render-output", path.join(renderDir, path.basename(renderOutput), border[0] + "-" + border[1] + "-" + border[2] + "-" + border[3]),
        "--render-format", settings.format,
        "--python-expr", pythonExpr
      ]
    });
    task.addCommand(command);
    renderTasks.push(task);
  }
  return renderTasks;
}

function authorMergeTask(settings, renderDir, renderOutput) {
  print("authorMergeTask(", renderDir, ")");
  const task = author.Task("merge", "blender");
  let pythonExpr = `import bpy

render = bpy.context.scene.render
bpy.context.scene.use_nodes = True
render.use_compositing = True
node_tree = bpy.context.scene.node_tree
overscan = 16

# TODO: check if the render layers node actually exists
feed_in_input = None
render_layers_node = None
for node in node_tree.nodes:
  if node.type == 'R_LAYERS':
    feed_in_input = node.outputs[0]
    render_layers_node = node
    break
for link in node_tree.links:
  if link.from_socket == feed_in_input:
    feed_in_output = link.to_socket

from os import listdir
from os.path import isfile, join
root = "${path.join(renderDir, path.basename(renderOutput))}/######"
image_files = [f for f in listdir(root) if isfile(join(root, f))]

image_nodes = []
translate_nodes = []
for image_file in image_files:
  image_node = node_tree.nodes.new('CompositorNodeImage')
  image_node.image = bpy.data.images.load(root + '/' + image_file)

  crop_node = node_tree.nodes.new('CompositorNodeCrop')
  left, top, right, bottom = image_file.split('-')
  if left == '0':
    crop_node.min_x = 0
    crop_node.max_x = ${settings.tile_size_x}
  else:
    crop_node.min_x = overscan
    crop_node.max_x = ${settings.tile_size_x} + overscan
  if top == '0':
    crop_node.max_y = 0
    crop_node.min_y = ${settings.tile_size_y}
  else:
    crop_node.max_y = overscan
    crop_node.min_y = ${settings.tile_size_y} + overscan

  translate_node = node_tree.nodes.new('CompositorNodeTranslate')
  translate_node.inputs[1].default_value = (int(left), int(top))
  node_tree.links.new(image_node.outputs[0], crop_node.inputs[0])
  node_tree.links.new(crop_node.outputs[0], translate_node.inputs[0])
  translate_nodes.append(translate_node)

alpha_overs = [node_tree.nodes.new('CompositorNodeAlphaOver') for _ in range(len(image_nodes) - 1)]
for i in range(len(image_nodes) - 1):
  if i == 0:
    node_tree.links.new(translate_nodes[i].outputs[0], alpha_overs[i].inputs[1])
  else:
    node_tree.links.new(alpha_overs[i - 1].outputs[0], alpha_overs[i].inputs[1])
  node_tree.links.new(translate_nodes[i + 1].outputs[0], alpha_overs[i].inputs[2])
node_tree.links.new(alpha_overs[-1].outputs[0], feed_in_output)
node_tree.nodes.remove(render_layers_node)
render.image_settings.file_format = 'PNG'
bpy.ops.render.render(write_still=True)`

  const command = author.Command("blender-render", {
    exe: "{blender}",
    exeArgs: "{blenderArgs}",
    argsBefore: [],
    blendfile: settings.blendfile,
    args: [
      "--render-output", path.join(renderDir, path.basename(renderOutput), "merged"),
      "--render-format", settings.format,
      "--python-expr", pythonExpr
    ]
  });
  task.addCommand(command);
  return task;
}
